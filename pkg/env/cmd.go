package env

import (
	"os/exec"
)

func GetCmd() string {
	cmd, err := exec.LookPath("cmd.exe")
	if err != nil {
		return ""
	}
	return cmd
}
