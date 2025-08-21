package app

import (
	"AirBox/internal/fyne"
	"AirBox/internal/global"
	"AirBox/internal/models"
	"AirBox/pkg/env"
	"AirBox/pkg/path"
	"path/filepath"
	"strings"
)

func AirBox() {
	global.Config.Unmarshal("./config.yaml")
	if !path.IsAbs(global.Config.Tool) {
		global.Config.Tool = filepath.Join(global.Config.Work, global.Config.Tool)
	}
	files := path.WalkFile(global.Config.Tool)
	global.Env = env.GetNewEnv(global.Config.Path)
	var programsFile []models.ProgramsFile
	for _, file := range files {
		if strings.Contains(file, "yaml") {
			var plf models.ProgramsFile
			plf.UnmarshalFromYaml(file)
			programsFile = append(programsFile, plf)
		}
	}

	fyne.MainWindow(programsFile)
}
