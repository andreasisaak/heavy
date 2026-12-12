package monitor

func ReadProcess(pid int) (Process, error) {
	return ReadProcProcess("/proc", pid)
}
