package main

import (
	"os"
	"syscall"

	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/detect"
	"github.com/andreasisaak/heavy/internal/sampler"
)

func measureDocker(options *daemon.Options, _, _ string) {
	options.Local = &sampler.LocalOptions{ProcRoot: "/proc", CgroupRoot: "/sys/fs/cgroup", PageSize: int64(os.Getpagesize()), Kill: syscall.Kill}
	if docker, found := detect.RealProgram("docker", os.Getenv("PATH")); found {
		options.Docker, options.DockerTimeout = docker, vmTimeout
	}
}
