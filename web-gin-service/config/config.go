package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Logic   LogicConfig   `yaml:"logic"`
	JWT     JWTConfig     `yaml:"jwt"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"` // "debug" | "release"
}

type LogicConfig struct {
	Address string `yaml:"address"` // e.g. "localhost:50051"
}

type JWTConfig struct {
	Secret string `yaml:"secret"`
}

var Global *Config

func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return err
	}
	Global = cfg
	return nil
}
