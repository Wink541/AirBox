package fyne

import (
	"AirBox/internal/global"
	"AirBox/internal/models"
	"path/filepath"

	"fyne.io/fyne/v2/widget"
)

func Button(buttons []models.Button, dir string, diyEnv bool) []*widget.Button {
	var Buttons []*widget.Button
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(global.Config.Work, dir)
	}
	for _, b := range buttons {
		if !filepath.IsAbs(b.Path) {
			b.Path = filepath.Join(dir, b.Path)
		}
		var env []string
		if diyEnv || b.DiyEnv {
			env = global.Env
		}
		Buttons = append(Buttons, widget.NewButton(b.Display, b.ToFunc(env)))
	}
	return Buttons
}
