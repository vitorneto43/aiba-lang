package local

import (
	"os/exec"
	"strconv"
	"syscall"
)

const semJanela = 0x08000000

func linhaWindows(c *exec.Cmd, l string) {
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: l, CreationFlags: semJanela}
}
func escondido(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: semJanela} }
func grupo(*exec.Cmd)       {}
func mata(c *exec.Cmd) {
	k := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid))
	escondido(k)
	k.Run()
}
