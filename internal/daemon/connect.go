package daemon

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/andreasisaak/heavy/internal/protocol"
)

const (
	connectTimeout = 2 * time.Second
	restartPause   = 200 * time.Millisecond
)

type ConnectOptions struct {
	StateDirectory string
	Binary         string
	Identity       protocol.Identity
	StartAfter     time.Duration
}

type Connection struct {
	Daemon     protocol.Hello
	connection net.Conn
	reader     *bufio.Reader
}

func (c *Connection) SetDeadline(deadline time.Time) error {
	return c.connection.SetDeadline(deadline)
}

func (c *Connection) Close() error {
	return c.connection.Close()
}

func (c *Connection) Send(message protocol.Message) error {
	return protocol.Write(c.connection, message)
}

func (c *Connection) Receive() (protocol.Message, error) {
	return protocol.ReadMessage(c.reader)
}

func Connect(options ConnectOptions) (*Connection, error) {
	socket, err := socketPath(options.StateDirectory)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(options.StateDirectory, 0o700); err != nil {
		return nil, fmt.Errorf("heavy: creating the state directory %s: %w", options.StateDirectory, err)
	}
	lock := filepath.Join(options.StateDirectory, "daemon.lock")
	deadline := time.Now().Add(options.StartAfter + connectTimeout)
	began := time.Now()
	var lastStart time.Time
	for {
		if raw, err := net.Dial("unix", socket); err == nil {
			connection, err := greetDaemon(raw, options.Identity, false)
			if err != nil {
				raw.Close()
				return nil, err
			}
			if !connection.Daemon.Handover {
				return connection, nil
			}
			raw.Close()
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("heavy: no daemon answered on %s within %s; see %s", socket, connectTimeout, filepath.Join(options.StateDirectory, "daemon.log"))
		}
		free, err := lockFree(lock)
		if err != nil {
			return nil, err
		}
		if free && time.Since(began) >= options.StartAfter && time.Since(lastStart) >= restartPause {
			if err := startDaemon(options); err != nil {
				return nil, err
			}
			lastStart = time.Now()
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func Reach(options ConnectOptions) (connection *Connection, found bool, err error) {
	socket, err := socketPath(options.StateDirectory)
	if err != nil {
		return nil, false, err
	}
	raw, err := net.Dial("unix", socket)
	if err != nil {
		return nil, false, nil
	}
	connection, err = greetDaemon(raw, options.Identity, true)
	if err != nil {
		raw.Close()
		return nil, false, err
	}
	return connection, true, nil
}

func greetDaemon(raw net.Conn, identity protocol.Identity, onlyReads bool) (*Connection, error) {
	if err := raw.SetDeadline(time.Now().Add(greetTimeout)); err != nil {
		return nil, fmt.Errorf("heavy: setting the deadline of the hello: %w", err)
	}
	hello := protocol.Hello{Protocol: protocol.Version, Version: identity.Version, Stamp: identity.Stamp, Reader: onlyReads}
	if err := protocol.Write(raw, hello); err != nil {
		return nil, fmt.Errorf("heavy: greeting the daemon: %w", err)
	}
	reader := bufio.NewReader(raw)
	answer, err := protocol.ReadHello(reader)
	if err != nil {
		return nil, fmt.Errorf("heavy: reading the daemon's hello: %w", err)
	}
	if answer.Error != "" {
		return nil, &RefusedError{Text: answer.Error}
	}
	if answer.Protocol != protocol.Version {
		return nil, &RefusedError{Text: fmt.Sprintf("heavy: the running daemon speaks protocol %d, this heavy %d; restart the session", answer.Protocol, protocol.Version)}
	}
	if err := raw.SetDeadline(time.Time{}); err != nil {
		return nil, fmt.Errorf("heavy: clearing the deadline of the hello: %w", err)
	}
	return &Connection{Daemon: answer, connection: raw, reader: reader}, nil
}

const greetTimeout = 5 * time.Second

type RefusedError struct {
	Text string
}

func (e *RefusedError) Error() string { return e.Text }

// Claude Code ends a stopped task, a monitor or a session together with every process below it by parent pid, so the
// daemon must not be a child of the heavy that starts it.
func startDaemon(options ConnectOptions) error {
	command := exec.Command(options.Binary, "--daemon", "--detach")
	command.Env = append(os.Environ(), "HEAVY_STATE_DIRECTORY="+options.StateDirectory)
	output, err := command.CombinedOutput()
	if err == nil {
		return nil
	}
	if said := strings.TrimSpace(string(output)); said != "" {
		return fmt.Errorf("heavy: starting the daemon through %s --daemon --detach failed: %w: %s", options.Binary, err, said)
	}
	return fmt.Errorf("heavy: starting the daemon through %s --daemon --detach failed: %w", options.Binary, err)
}

func Detach(binary string) error {
	command := exec.Command(binary, "--daemon")
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return fmt.Errorf("heavy: starting the daemon %s --daemon failed: %w", binary, err)
	}
	return command.Process.Release()
}
