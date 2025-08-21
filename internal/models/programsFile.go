package models

import (
	"os"

	"gopkg.in/yaml.v3"
)

type ProgramsFile struct {
	Tag     string   `json:"tag" yaml:"tag"`
	BaseDir string   `json:"baseDir" yaml:"baseDir"`
	DiyEnv  bool     `json:"diyEnv" yaml:"diyEnv"`
	Buttons []Button `json:"buttons,omitempty" yaml:"buttons,omitempty"`
}

func (programsLoadFile *ProgramsFile) MarshalToYaml(path string) {
	data, err := yaml.Marshal(programsLoadFile)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(path, data, os.ModePerm)
	if err != nil {
		panic(err)
	}
}

func (programsLoadFile *ProgramsFile) UnmarshalFromYaml(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	err = yaml.Unmarshal(data, programsLoadFile)
	if err != nil {
		panic(err)
	}
}
