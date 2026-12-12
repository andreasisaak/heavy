package sampler

import "os"

func ReadHost() (HostSample, error) {
	return ReadProcHost("/proc", int64(os.Getpagesize()))
}
