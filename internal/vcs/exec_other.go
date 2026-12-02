//go:build !windows

package vcs

import "os/exec"

func hideWindow(*exec.Cmd) {}

// RunTree runs cmd. On Linux a killed tool's helpers do not keep the working folder busy.
func RunTree(cmd *exec.Cmd) error { return cmd.Run() }
