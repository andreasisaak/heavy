package helper

type Request struct {
	Type   string `json:"type"`
	Tag    string `json:"tag,omitempty"`
	Signal string `json:"signal,omitempty"`
	PIDs   []int  `json:"pids,omitempty"`
}

type Response struct {
	Sample   *Sample   `json:"sample,omitempty"`
	Found    *Found    `json:"found,omitempty"`
	Usage    *Usage    `json:"usage,omitempty"`
	Signaled *Signaled `json:"signaled,omitempty"`
	Error    string    `json:"error,omitempty"`
}

type Sample struct {
	MemAvailableBytes int64     `json:"mem_available_bytes"`
	SwapOutBytes      int64     `json:"swap_out_bytes"`
	Load1             float64   `json:"load1"`
	Cores             int       `json:"cores"`
	Pressure          *Pressure `json:"pressure,omitempty"`
}

type Pressure struct {
	Memory Stall `json:"memory"`
	CPU    Stall `json:"cpu"`
	IO     Stall `json:"io"`
}

type Stall struct {
	Some float64 `json:"some"`
	Full float64 `json:"full"`
}

type Found struct {
	Processes []Process `json:"processes"`
}

type Process struct {
	PID       int    `json:"pid"`
	RSSBytes  int64  `json:"rss_bytes"`
	Container string `json:"container"`
}

type Usage struct {
	Containers []Container `json:"containers"`
}

type Container struct {
	ID       string `json:"id"`
	RSSBytes int64  `json:"rss_bytes"`
}

type Signaled struct {
	Sent    []int `json:"sent"`
	Skipped []int `json:"skipped"`
}
