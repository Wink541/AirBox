package models

import "AirBox/internal/inModels"

type Button struct {
	Display string `json:"display" yaml:"display"`
	inModels.Program
}
