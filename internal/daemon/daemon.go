package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/andreasisaak/heavy/internal/foreign"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/procs"
	"github.com/andreasisaak/heavy/internal/protocol"
	"github.com/andreasisaak/heavy/internal/sampler"
	"github.com/andreasisaak/heavy/internal/slots"
)

// maxSocketPath is the longest socket path macOS takes: sun_path holds 104 bytes with the closing zero.
const maxSocketPath = 103

type Options struct {
	StateDirectory string
	Identity       protocol.Identity
	Clock          Clock
	IdleTimeout    time.Duration
	HelloTimeout   time.Duration
	ReadHost       func() (sampler.HostSample, error)
	PersonalList   string
	InstalledStamp func() (string, error)
	RedrawHerdr    func() error
	VM             *sampler.VMOptions
	WithoutVM      string
	Local          *sampler.LocalOptions
	Docker         string
	DockerTimeout  time.Duration
	MachineConfig  string
}

const adoptionWindow = 5 * time.Second

const containerRefresh = 30 * time.Second

func StateDirectory() (string, error) {
	if directory := os.Getenv("HEAVY_STATE_DIRECTORY"); directory != "" {
		return directory, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("heavy: finding the home directory for the state directory: %w", err)
	}
	return filepath.Join(home, ".cache", "heavy"), nil
}

func socketPath(stateDirectory string) (string, error) {
	socket := filepath.Join(stateDirectory, "daemon.sock")
	if len(socket) > maxSocketPath {
		return "", fmt.Errorf("heavy: the socket path %s has %d bytes, more than the %d macOS allows; set HEAVY_STATE_DIRECTORY to a shorter directory", socket, len(socket), maxSocketPath)
	}
	return socket, nil
}

func Run(ctx context.Context, options Options) error {
	socket, err := socketPath(options.StateDirectory)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(options.StateDirectory, 0o700); err != nil {
		return fmt.Errorf("heavy: creating the state directory %s: %w", options.StateDirectory, err)
	}
	logPath := filepath.Join(options.StateDirectory, "daemon.log")
	lock, holder, err := acquireLock(filepath.Join(options.StateDirectory, "daemon.lock"))
	if errors.Is(err, errHeld) {
		return logHeld(logPath, holder)
	}
	if err != nil {
		return err
	}
	defer lock.Close()
	log, err := openRotatingLog(logPath)
	if err != nil {
		return err
	}
	defer log.Close()
	logger := slog.New(slog.NewJSONHandler(log, nil))
	crashed, err := removeStaleSocket(socket, logger)
	if err != nil {
		return err
	}
	handedRuns, err := takeAdoptionMark(options.StateDirectory, logger)
	if err != nil {
		return err
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		logger.Error("listening failed", "socket", socket, "error", err.Error())
		return fmt.Errorf("heavy: listening on %s: %w", socket, err)
	}
	vmNote := "not measured: " + options.WithoutVM
	switch {
	case options.Local != nil:
		vmNote = "the machine itself, " + options.Local.ProcRoot
	case options.VM != nil:
		vmNote = "helper " + options.VM.Image
	}
	logger.Info("daemon started", "pid", os.Getpid(), "version", options.Identity.Version, "stamp", options.Identity.Stamp, "protocol", protocol.Version,
		"vm", vmNote)
	current := &server{
		identity: options.Identity, readInstalled: options.InstalledStamp, redrawHerdr: options.RedrawHerdr, logger: logger, helloTimeout: options.HelloTimeout, handover: make(chan protocol.Identity, 1),
		connections: map[net.Conn]bool{}, subscribers: map[*subscriber]bool{}, checkouts: map[string]string{}, clock: options.Clock, stateDirectory: options.StateDirectory, readHost: options.ReadHost,
		personalList: options.PersonalList, machine: sampler.NewMachine(), load: lists.DefaultLoad(), personalLoad: lists.DefaultLoad(),
		jobs: make(chan func(), 64), worked: make(chan struct{}),
		machineConfig: options.MachineConfig, slots: slots.NewPool(),
	}
	docker, dockerTimeout := options.Docker, options.DockerTimeout
	switch {
	case options.Local != nil:
		current.vm = sampler.NewLocal(*options.Local)
	case options.VM != nil:
		vm := *options.VM
		vm.Now, vm.Logger = options.Clock.Now, logger
		current.vm = sampler.NewVM(vm)
		docker, dockerTimeout = vm.Docker, vm.Timeout
	default:
		current.machine.VMFailed(errors.New(options.WithoutVM))
	}
	if current.vm != nil {
		defer current.vm.Close()
		if docker != "" {
			current.docker = procs.NewSystemDocker(docker, dockerTimeout, containerRefresh, options.Clock.Now)
			current.dockerProgram, current.dockerTimeout = docker, dockerTimeout
			current.foreign = foreign.NewNotifier(foreign.MainCheckout)
		}
	}
	go current.work()
	if crashed || handedRuns {
		current.adoptUntil = options.Clock.Now().Add(adoptionWindow)
	}
	current.cleanHistory()
	current.sample()
	accepted := make(chan struct{})
	go func() {
		current.accept(listener)
		close(accepted)
	}()
	reason := current.serve(ctx, options)
	listener.Close()
	<-accepted
	current.state.Lock()
	current.closing = true
	runs := len(current.queue.runs)
	current.state.Unlock()
	if runs > 0 {
		leaveAdoptionMark(options.StateDirectory, runs, logger)
	}
	current.closeConnections()
	close(current.jobs)
	<-current.worked
	logger.Info("daemon ends", reason...)
	return nil
}

func (s *server) serve(ctx context.Context, options Options) []any {
	idleSince := options.Clock.Now()
	for tick := 1; ; tick++ {
		select {
		case <-ctx.Done():
			return []any{"reason", "stopped"}
		case client := <-s.handover:
			return []any{"reason", "a newer heavy takes over", "newer_version", client.Version, "newer_stamp", client.Stamp}
		case now := <-options.Clock.Ticks():
			if tick%ticksPerSample == 0 {
				s.sample()
			}
			if now.YearDay() != s.cleaned.YearDay() || now.Year() != s.cleaned.Year() {
				s.cleanHistory()
			}
			s.redraw(now)
			if !s.idle() {
				idleSince = now
			} else if now.Sub(idleSince) >= options.IdleTimeout {
				return []any{"reason", "idle for " + options.IdleTimeout.String()}
			}
		}
	}
}

func logHeld(path string, holder int) error {
	file, err := openAppend(path)
	if err != nil {
		return err
	}
	defer file.Close()
	slog.New(slog.NewJSONHandler(file, nil)).Info("daemon already running", "holder", holder)
	return nil
}

func removeStaleSocket(socket string, logger *slog.Logger) (bool, error) {
	err := os.Remove(socket)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		logger.Error("removing the stale socket failed", "socket", socket, "error", err.Error())
		return false, fmt.Errorf("heavy: removing the stale socket %s: %w", socket, err)
	}
	logger.Info("removed the socket of a crashed daemon", "socket", socket)
	return true, nil
}
