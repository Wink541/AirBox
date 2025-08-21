package models

import (
	"os"

	"gopkg.in/yaml.v3"
)

type ConfigFile struct {
	Work string   `yaml:"work"`
	Tool string   `yaml:"tool"`
	Path []string `yaml:"path"`
}

func (configFile *ConfigFile) Unmarshal(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	err = yaml.Unmarshal(data, configFile)
	if err != nil {
		panic(err)
	}
}

func (configFile *ConfigFile) Marshal(path string) {
	data, err := yaml.Marshal(configFile)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		panic(err)
	}
}
