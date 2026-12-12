package daemon

import (
	"log/slog"
	"net"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/andreasisaak/heavy/internal/foreign"
	"github.com/andreasisaak/heavy/internal/history"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/procs"
	"github.com/andreasisaak/heavy/internal/protocol"
	"github.com/andreasisaak/heavy/internal/sampler"
	"github.com/andreasisaak/heavy/internal/scheduler"
	"github.com/andreasisaak/heavy/internal/slots"
)

type server struct {
	identity       protocol.Identity
	readInstalled  func() (string, error)
	redrawHerdr    func() error
	redrawnFor     string
	redrawnAt      time.Time
	redrawing      atomic.Bool
	redrawError    string
	logger         *slog.Logger
	helloTimeout   time.Duration
	handover       chan protocol.Identity
	mutex          sync.Mutex
	connections    map[net.Conn]bool
	handlers       sync.WaitGroup
	clock          Clock
	stateDirectory string
	readHost       func() (sampler.HostSample, error)
	personalList   string
	state          sync.Mutex
	queue          queue
	subscribers    map[*subscriber]bool
	machine        *sampler.Machine
	vm             machineHelper
	docker         procs.Docker
	dockerProgram  string
	dockerTimeout  time.Duration
	foreign        *foreign.Notifier
	foreignAt      time.Time
	detailAt       time.Time
	biggest        []protocol.ForeignContainer
	biggestAt      time.Time
	checkouts      map[string]string
	jobs           chan func()
	worked         chan struct{}
	sampledAt      time.Time
	lastResume     time.Time
	lastRestart    time.Time
	load           lists.Load
	personalLoad   lists.Load
	loadError      string
	machineConfig  string
	limit          slots.Config
	limited        bool
	limitError     string
	slots          *slots.Pool
	adoptUntil     time.Time
	closing        bool
	cleaned        time.Time
}

func (s *server) cleanHistory() {
	s.cleaned = s.clock.Now()
	if err := history.Clean(filepath.Join(s.stateDirectory, "history"), s.cleaned); err != nil {
		s.logger.Error("deleting old history files failed", "error", err.Error())
	}
}

func (s *server) accept(listener net.Listener) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		s.mutex.Lock()
		s.connections[connection] = true
		s.handlers.Add(1)
		s.mutex.Unlock()
		go s.handle(connection)
	}
}

func (s *server) closeConnections() {
	s.mutex.Lock()
	for connection := range s.connections {
		connection.Close()
	}
	s.mutex.Unlock()
	s.handlers.Wait()
}

func (s *server) installedStamp() string {
	stamp, err := s.readInstalled()
	if err != nil {
		s.logger.Warn("reading the stamp of the installed build failed", "error", err.Error())
		return ""
	}
	return stamp
}

func (s *server) holdsARunANewDaemonWouldLose() bool {
	s.state.Lock()
	defer s.state.Unlock()
	now := s.clock.Now()
	for _, current := range s.queue.runs {
		if !current.survivesANewDaemon(now) {
			return true
		}
	}
	return false
}

func (current *run) survivesANewDaemon(now time.Time) bool {
	if current.stopping || current.endingForARestart(now) {
		return false
	}
	announcedAgainAsWaiting := current.status == scheduler.Waiting
	announcedAgainAsRunning := current.status == scheduler.Running && current.processGroup > 1
	return announcedAgainAsWaiting || announcedAgainAsRunning
}

func (current *run) endingForARestart(now time.Time) bool {
	return current.restarting || now.Before(current.restartedAt.Add(procs.KillAfter))
}

func (s *server) idle() bool {
	s.state.Lock()
	defer s.state.Unlock()
	return len(s.queue.runs) == 0 && len(s.subscribers) == 0
}
