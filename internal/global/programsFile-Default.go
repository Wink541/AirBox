package global

import (
	"AirBox/internal/inModels"
	"AirBox/internal/models"
)

var DefaultProgramsFile = models.ProgramsFile{
	Tag:     "1",
	BaseDir: "1",
	Buttons: []models.Button{
		{
			Display: "test",
			Program: inModels.Program{
				Path:  "test",
				Cmd:   "test",
				Admin: false,
			},
		},
		{
			Display: "test",
			Program: inModels.Program{
				Path:  "test",
				Cmd:   "test",
				Admin: false,
			},
		},
		{
			Display: "test",
			Program: inModels.Program{
				Path:  "test",
				Cmd:   "test",
				Admin: false,
			},
		},
		{
			Display: "test",
			Program: inModels.Program{
				Path:  "test",
				Cmd:   "test",
				Admin: false,
			},
		},
		{
			Display: "test",
			Program: inModels.Program{
				Path:  "test",
				Cmd:   "test",
				Admin: false,
			},
		},
	},
}
