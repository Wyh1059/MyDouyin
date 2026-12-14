//go:build !windows

package app

import "os/exec"

func hideExecWindow(*exec.Cmd) {}
