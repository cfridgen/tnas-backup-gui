//go:build !linux

package main

import (
	"os"
	"os/exec"
)

func setDeathSignal(cmd *exec.Cmd) {}

func tryLockFile(f *os.File) error { return nil }
