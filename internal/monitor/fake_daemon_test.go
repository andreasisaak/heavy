package monitor_test

import (
	"bufio"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/andreasisaak/heavy/internal/protocol"
)

const patience = 5 * time.Second

type fakeDaemon struct {
	listener net.Listener
	hello    protocol.Hello
	links    chan *fakeLink
	mutex    sync.Mutex
	open     []net.Conn
}

type fakeLink struct {
	connection net.Conn
	first      protocol.Message
	err        error
}

func startFakeDaemon(t *testing.T, state string) *fakeDaemon {
	t.Helper()
	return startFakeDaemonWith(t, state, protocol.Hello{Protocol: protocol.Version})
}

func startFakeDaemonWith(t *testing.T, state string, hello protocol.Hello) *fakeDaemon {
	t.Helper()
	listener, err := net.Listen("unix", filepath.Join(state, "daemon.sock"))
	if err != nil {
		t.Fatalf("listening as the fake daemon: %v", err)
	}
	fake := &fakeDaemon{listener: listener, hello: hello, links: make(chan *fakeLink, 8)}
	go fake.serve()
	t.Cleanup(fake.close)
	return fake
}

func (f *fakeDaemon) serve() {
	for {
		connection, err := f.listener.Accept()
		if err != nil {
			return
		}
		f.mutex.Lock()
		f.open = append(f.open, connection)
		f.mutex.Unlock()
		reader := bufio.NewReader(connection)
		link := &fakeLink{connection: connection}
		if _, link.err = protocol.ReadHello(reader); link.err == nil {
			if link.err = protocol.Write(connection, f.hello); link.err == nil {
				if f.hello.Error != "" || f.hello.Protocol != protocol.Version {
					connection.Close()
					continue
				}
				link.first, link.err = protocol.ReadMessage(reader)
			}
		}
		f.links <- link
	}
}

func (f *fakeDaemon) close() {
	f.listener.Close()
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for _, connection := range f.open {
		connection.Close()
	}
}

func (f *fakeDaemon) connections() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return len(f.open)
}

func (f *fakeDaemon) next(t *testing.T) *fakeLink {
	t.Helper()
	select {
	case link := <-f.links:
		if link.err != nil {
			t.Fatalf("the fake daemon greeting the monitor: %v", link.err)
		}
		return link
	case <-time.After(patience):
		t.Fatalf("the monitor did not subscribe within %s", patience)
		return nil
	}
}

func (f *fakeDaemon) subscribed(t *testing.T, want protocol.Subscribe) *fakeLink {
	t.Helper()
	link := f.next(t)
	if link.first.Type != protocol.TypeSubscribe || link.first.Subscribe == nil || *link.first.Subscribe != want {
		t.Fatalf("the monitor sent %+v, want a subscription %+v", link.first, want)
	}
	link.send(t, protocol.Message{Type: protocol.TypeSubscribe, Subscribe: &want})
	return link
}

func (l *fakeLink) send(t *testing.T, message protocol.Message) {
	t.Helper()
	if err := protocol.Write(l.connection, message); err != nil {
		t.Fatalf("the fake daemon sending %+v: %v", message, err)
	}
}

func (l *fakeLink) event(t *testing.T, event protocol.Event) {
	t.Helper()
	l.send(t, protocol.Message{Type: protocol.TypeEvent, Event: &event})
}
