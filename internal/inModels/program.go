package inModels

import (
	"AirBox/internal/process"
	"AirBox/pkg/env"
	"AirBox/pkg/path"
)

type Program struct {
	Path   string `json:"path" yaml:"path"`
	Cmd    string `json:"cmd" yaml:"cmd"`
	Admin  bool   `json:"admin,omitempty" yaml:"admin,omitempty"`
	DiyEnv bool   `json:"diyEnv,omitempty" yaml:"diyEnv,omitempty"`
}

func (program *Program) ParseToProcessParam(Env []string) ProcessParam {

	var hideWindow bool
	var cmdLine string
	dir, file, exist := path.Parse(program.Path)

	if exist {
		if file == "" {
			cmdLine = "/K " + program.Cmd
			file = env.GetCmd()
			hideWindow = false
		} else {
			if program.Cmd != "" {
				cmdLine = "/C " + program.Cmd
				file = env.GetCmd()
				hideWindow = true
			} else {
				hideWindow = false
			}
		}

	} else {
		cmdLine = "/K echo `" + file + " not exist !`"
		dir = env.GetSystem32()
		file = env.GetCmd()
		hideWindow = false
	}

	return ProcessParam{
		Dir:        dir,
		File:       file,
		CmdLine:    cmdLine,
		Env:        Env,
		HideWindow: hideWindow,
		Token:      0,
	}
}

func (program *Program) ToFunc(Env []string) func() {
	return func() {
		param := program.ParseToProcessParam(Env)
		go process.WindowsProcess(param.Param())
	}
}
