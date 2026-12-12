package procs

func (SystemHost) RSS(group int) (int64, error) {
	return GroupRSS("/proc", group)
}
