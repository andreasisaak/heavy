package dashboard

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/andreasisaak/heavy/internal/protocol"
)

const RefreshEvery = 2 * time.Second

const defaultWidth = 80

type Options struct {
	Host     string
	Fetch    func() (protocol.Status, error)
	Send     func(protocol.Message) (string, error)
	Now      func() time.Time
	Estimate func() int64
}

type Model struct {
	options  Options
	width    int
	status   protocol.Status
	fetchErr error
	now      time.Time
	cursor   int
	selected string
	asking   *protocol.RunStatus
	note     note
}

type note struct {
	text   string
	failed bool
}

type tickMsg struct{}

type fetchedMsg struct {
	status protocol.Status
	err    error
}

type answerMsg struct {
	line string
	err  error
}

func New(options Options) Model {
	return Model{options: options, width: defaultWidth, now: options.Now()}
}

func (m Model) Init() tea.Cmd {
	return m.fetch
}

func (m Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		m.width = message.Width
	case fetchedMsg:
		return m.answered(message), tea.Tick(RefreshEvery, func(time.Time) tea.Msg { return tickMsg{} })
	case tickMsg:
		return m, m.fetch
	case answerMsg:
		m.note = note{text: message.line}
		if message.err != nil {
			m.note = note{text: message.err.Error(), failed: true}
		}
	case tea.KeyPressMsg:
		return m.pressed(message)
	}
	return m, nil
}

func (m Model) fetch() tea.Msg {
	status, err := m.options.Fetch()
	return fetchedMsg{status: status, err: err}
}

func (m Model) answered(message fetchedMsg) Model {
	m.now = m.options.Now()
	m.fetchErr = message.err
	if message.err != nil {
		return m
	}
	m.status = message.status
	open := m.open()
	for index, current := range open {
		if current.ID == m.selected {
			m.cursor = index
		}
	}
	return m.moveTo(m.cursor)
}

func (m Model) moveTo(row int) Model {
	open := m.open()
	m.cursor = max(0, min(row, len(open)-1))
	m.selected = ""
	if len(open) > 0 {
		m.selected = open[m.cursor].ID
	}
	return m
}

func (m Model) open() []protocol.RunStatus {
	var open []protocol.RunStatus
	for _, current := range m.status.Runs {
		if current.State == "running" || current.State == "paused" || current.State == "waiting" {
			open = append(open, current)
		}
	}
	return open
}

func (m Model) selectedRun() *protocol.RunStatus {
	open := m.open()
	if len(open) == 0 {
		return nil
	}
	return &open[m.cursor]
}
