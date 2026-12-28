//go:build linux

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// setDeathSignal: Kindprozess bekommt SIGTERM, wenn der Elternprozess endet.
func setDeathSignal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}

// tryLockFile: exklusive, nicht blockierende Kernel-Sperre; endet automatisch mit dem Prozess.
func tryLockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
