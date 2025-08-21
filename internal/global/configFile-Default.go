package global

import "AirBox/internal/models"

var DefaultConfigFile = models.ConfigFile{
	Work: "H:\\AirBox",
	Tool: "tool",
	Path: []string{
		"F:\\",
		"G:\\",
	},
}
