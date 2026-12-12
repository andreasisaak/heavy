package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
)

const (
	TypeRegister  = "register"
	TypeWaiting   = "waiting"
	TypeStart     = "start"
	TypePause     = "pause"
	TypeResume    = "resume"
	TypeTerminate = "terminate"
	TypeRestart   = "restart"
	TypeRed       = "red"
	TypePrint     = "print"
	TypeEnded     = "ended"
	TypeStatus    = "status"
	TypeForward   = "forward"
	TypeSubscribe = "subscribe"
	TypeEvent     = "event"
	TypeError     = "error"
)

type Message struct {
	Type      string     `json:"type"`
	Register  *Register  `json:"register,omitempty"`
	Waiting   *Waiting   `json:"waiting,omitempty"`
	Start     *Start     `json:"start,omitempty"`
	Pause     *Target    `json:"pause,omitempty"`
	Resume    *Target    `json:"resume,omitempty"`
	Terminate *Target    `json:"terminate,omitempty"`
	Restart   *Target    `json:"restart,omitempty"`
	Red       *Red       `json:"red,omitempty"`
	Print     *Print     `json:"print,omitempty"`
	Ended     *Ended     `json:"ended,omitempty"`
	Status    *Status    `json:"status,omitempty"`
	Forward   *Forward   `json:"forward,omitempty"`
	Subscribe *Subscribe `json:"subscribe,omitempty"`
	Event     *Event     `json:"event,omitempty"`
	Error     *Failure   `json:"error,omitempty"`
}

type Register struct {
	Label     string    `json:"label"`
	Command   []string  `json:"command"`
	Directory string    `json:"directory"`
	Checkout  string    `json:"checkout"`
	Worktree  string    `json:"worktree"`
	Session   string    `json:"session"`
	Agent     string    `json:"agent"`
	Pane      string    `json:"pane"`
	ClientPID int       `json:"client_pid"`
	Exclusive bool      `json:"exclusive"`
	Restart   bool      `json:"restart"`
	Adopt     *Adoption `json:"adopt,omitempty"`
}

type Adoption struct {
	ID           string  `json:"id"`
	State        string  `json:"state"`
	Since        int64   `json:"since"`
	Order        float64 `json:"order"`
	ProcessGroup int     `json:"process_group"`
	Cores        int     `json:"cores"`
}

type Waiting struct {
	ID       string  `json:"id"`
	Order    float64 `json:"order"`
	Position int     `json:"position"`
	Since    int64   `json:"since"`
}

type Start struct {
	ID           string `json:"id"`
	Cores        int    `json:"cores"`
	Since        int64  `json:"since"`
	ProcessGroup int    `json:"process_group"`
}

type Red struct {
	Line string `json:"line"`
}

type Target struct {
	ID string `json:"id"`
}

type Print struct {
	Line string `json:"line"`
}

type Ended struct {
	ExitStatus int    `json:"exit_status"`
	Red        string `json:"red,omitempty"`
}

type Status struct {
	Runs     []RunStatus `json:"runs"`
	VM       string      `json:"vm"`
	Monitors []string    `json:"monitors"`
	Detail   bool        `json:"detail,omitempty"`
	Machine  *Machine    `json:"machine,omitempty"`
}

type Machine struct {
	Cores             int                `json:"cores"`
	VMMeasured        bool               `json:"vm_measured"`
	VMAvailableBytes  int64              `json:"vm_available_bytes"`
	SwapOutBytesPer2s int64              `json:"swap_out_bytes_per_2s"`
	Load1             float64            `json:"load1"`
	HostFreePercent   int                `json:"host_free_percent"`
	FreeSeries        []int64            `json:"free_series"`
	Foreign           []ForeignContainer `json:"foreign"`
	Recent            []Result           `json:"recent"`
}

type ForeignContainer struct {
	Name     string `json:"name"`
	Checkout string `json:"checkout"`
	Bytes    int64  `json:"bytes"`
}

type Result struct {
	Label      string `json:"label"`
	Checkout   string `json:"checkout"`
	ExitStatus int    `json:"exit_status"`
	Reason     string `json:"reason"`
	Started    int64  `json:"started"`
	Ended      int64  `json:"ended"`
}

type RunStatus struct {
	State          string  `json:"state"`
	PID            int     `json:"pid"`
	Since          int64   `json:"since"`
	Order          float64 `json:"order"`
	Directory      string  `json:"directory"`
	Label          string  `json:"label"`
	Command        string  `json:"command"`
	Agent          string  `json:"agent"`
	Pane           string  `json:"pane"`
	Session        string  `json:"session"`
	Position       int     `json:"position"`
	Ended          int64   `json:"ended"`
	ExitStatus     int     `json:"exit_status"`
	Expires        int64   `json:"expires"`
	ID             string  `json:"id"`
	Checkout       string  `json:"checkout"`
	Budget         int     `json:"budget"`
	RSSBytes       int64   `json:"rss_bytes"`
	PredictedBytes int64   `json:"predicted_bytes"`
	PausedReason   string  `json:"paused_reason"`
	Restarts       int     `json:"restarts"`
	// Waits says what keeps a waiting run from starting now, "" for the other runs. The daemon sends it to a heavy
	// since WaitsSince only: older ones read the status strictly and fail on a field they do not know.
	Waits string `json:"waits,omitempty"`
}

const WaitsSince = "1.3.0"

type Forward struct {
	Position int `json:"position"`
}

type Subscribe struct {
	ClaudePID int    `json:"claude_pid,omitempty"`
	Session   string `json:"session,omitempty"`
}

type Event struct {
	Session  string `json:"session,omitempty"`
	Checkout string `json:"checkout,omitempty"`
	Line     string `json:"line"`
}

type Failure struct {
	Text string `json:"text"`
}

func (m Message) payloads() []string {
	present := map[string]bool{
		TypeRegister: m.Register != nil, TypeWaiting: m.Waiting != nil, TypeStart: m.Start != nil,
		TypePause: m.Pause != nil, TypeResume: m.Resume != nil, TypeTerminate: m.Terminate != nil, TypeRestart: m.Restart != nil, TypeRed: m.Red != nil,
		TypePrint: m.Print != nil, TypeEnded: m.Ended != nil, TypeStatus: m.Status != nil,
		TypeForward: m.Forward != nil, TypeSubscribe: m.Subscribe != nil, TypeEvent: m.Event != nil,
		TypeError: m.Error != nil,
	}
	var names []string
	for name, held := range present {
		if held {
			names = append(names, name)
		}
	}
	return names
}

func ReadMessage(reader *bufio.Reader) (Message, error) {
	line, err := readLine(reader)
	if err != nil {
		return Message{}, err
	}
	var message Message
	if err := json.Unmarshal(line, &message); err != nil {
		return Message{}, fmt.Errorf("heavy: expected a message of protocol %d, got %s: %w", Version, line, err)
	}
	if payloads := message.payloads(); len(payloads) != 1 || payloads[0] != message.Type {
		return Message{}, fmt.Errorf("heavy: expected a message whose payload fits its type, got %s", line)
	}
	return message, nil
}
