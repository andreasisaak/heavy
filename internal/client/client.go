package client

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/protocol"
)

type Options struct {
	Argv      []string
	Directory string
	Agent     string
	Connect   daemon.ConnectOptions
	Stdout    io.Writer
	Stderr    io.Writer
}

const killAfter = 10 * time.Second

func Run(options Options) int {
	if _, err := exec.LookPath(options.Argv[0]); err != nil {
		fmt.Fprintf(options.Stderr, "heavy: found no command %s, so nothing waits in the queue. To see the queue: heavy --status.\n", options.Argv[0])
		return 127
	}
	register, patterns, err := describe(options)
	if err != nil {
		fmt.Fprintln(options.Stderr, err)
		return 1
	}
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)
	current := &session{options: options, register: register, signals: signals}
	if len(patterns) > 0 {
		current.watch = &watched{patterns: patterns, hits: make(chan string, 1)}
	}
	return current.run()
}

type session struct {
	options    Options
	register   protocol.Register
	signals    chan os.Signal
	link       *daemon.Connection
	messages   chan received
	adoption   *protocol.Adoption
	printed    bool
	command    *exec.Cmd
	exited     chan int
	restarting bool
	watch      *watched
	redLine    string
	redAt      time.Time
}

type received struct {
	message protocol.Message
	err     error
}

func (s *session) run() int {
	if err := s.connect(0); err != nil {
		fmt.Fprintln(s.options.Stderr, err)
		return 1
	}
	for {
		select {
		case incoming := <-s.messages:
			if status, done := s.handle(incoming); done {
				return status
			}
		case line := <-s.hits():
			s.redStop(line)
		case exitStatus := <-s.exited:
			s.flush()
			if s.redLine != "" {
				return s.redEnd(exitStatus)
			}
			if s.restarting {
				s.waitAgain(exitStatus)
				continue
			}
			if s.report(exitStatus) {
				continue
			}
			return exitStatus
		case caught := <-s.signals:
			return s.interrupted(caught.(syscall.Signal))
		}
	}
}

func (s *session) connect(startAfter time.Duration) error {
	options := s.options.Connect
	options.StartAfter = startAfter
	link, err := daemon.Connect(options)
	if err != nil {
		return err
	}
	register := s.register
	register.Adopt = s.adoption
	if err := link.Send(protocol.Message{Type: protocol.TypeRegister, Register: &register}); err != nil {
		link.Close()
		return fmt.Errorf("heavy: announcing the run to the daemon: %w", err)
	}
	s.link, s.messages = link, make(chan received, 8)
	go read(link, s.messages)
	return nil
}

func read(link *daemon.Connection, messages chan<- received) {
	for {
		message, err := link.Receive()
		messages <- received{message: message, err: err}
		if err != nil {
			return
		}
	}
}

func (s *session) handle(incoming received) (status int, done bool) {
	if incoming.err != nil {
		return s.reconnect()
	}
	message := incoming.message
	switch message.Type {
	case protocol.TypeWaiting:
		s.waiting(*message.Waiting)
	case protocol.TypeStart:
		if err := s.start(*message.Start); err != nil {
			fmt.Fprintln(s.options.Stderr, err)
			s.report(127)
			return 127, true
		}
	case protocol.TypePrint:
		fmt.Fprintln(s.options.Stdout, message.Print.Line)
	case protocol.TypeRestart:
		s.restarting = true
	case protocol.TypeError:
		fmt.Fprintln(s.options.Stderr, message.Error.Text)
		if s.command != nil {
			status := <-s.exited
			s.flush()
			return status, true
		}
		return 1, true
	default:
		fmt.Fprintf(s.options.Stderr, "heavy: the daemon sent a %s message a run does not take\n", message.Type)
		return 1, true
	}
	return 0, false
}

func (s *session) waiting(waiting protocol.Waiting) {
	s.adoption = &protocol.Adoption{ID: waiting.ID, State: "waiting", Since: waiting.Since, Order: waiting.Order}
	if !s.printed {
		s.printed = true
		fmt.Fprintf(s.options.Stdout, "heavy: waiting since %s, #%d in the queue\n", clock(waiting.Since), waiting.Position)
	}
}

func (s *session) hits() <-chan string {
	if s.watch == nil {
		return nil
	}
	return s.watch.hits
}

func (s *session) waitAgain(exitStatus int) {
	if err := s.link.Send(protocol.Message{Type: protocol.TypeEnded, Ended: &protocol.Ended{ExitStatus: exitStatus}}); err != nil {
		fmt.Fprintf(s.options.Stderr, "heavy: telling the daemon the end of the restarted command failed: %v\n", err)
	}
	s.command, s.exited, s.restarting, s.printed = nil, nil, false, false
}

func clock(unix int64) string {
	return time.Unix(unix, 0).Format("15:04:05")
}
