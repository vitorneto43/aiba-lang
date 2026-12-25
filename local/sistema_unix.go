//go:build !windows

package local

import (
	"os/exec"
	"syscall"
)

func linhaWindows(*exec.Cmd, string) {}
func escondido(*exec.Cmd)            {}
func grupo(c *exec.Cmd)              { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func mata(c *exec.Cmd)               { syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
