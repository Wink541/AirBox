package inModels

import (
	"syscall"
)

type ProcessParam struct {
	Dir        string
	File       string
	CmdLine    string
	Env        []string
	HideWindow bool
	Token      syscall.Token
}

func (processParam *ProcessParam) Param() (string, string, string, []string, bool, syscall.Token) {
	return processParam.Dir,
		processParam.File,
		processParam.CmdLine,
		processParam.Env,
		processParam.HideWindow,
		processParam.Token
}
