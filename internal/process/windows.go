package process

import (
	"fmt"
	"os"
	"syscall"
)

func WindowsProcess(dir, file, cmdline string, env []string, window bool, token syscall.Token) {
	procAttr := &os.ProcAttr{
		Dir:   dir,
		Env:   env,
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
		Sys: &syscall.SysProcAttr{
			HideWindow: window,
			CmdLine:    cmdline,
			Token:      token,
		},
	}
	_, err := os.StartProcess(file, []string{}, procAttr)
	if err != nil {
		fmt.Println(err)
	}
}
