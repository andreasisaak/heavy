//go:build !darwin && !linux

package main

import "github.com/andreasisaak/heavy/internal/daemon"

func measureDocker(options *daemon.Options, _, _ string) {
	options.WithoutVM = "heavy measures docker on macOS and Linux only"
}
