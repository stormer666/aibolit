package config

import (
	"errors"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Port               string `yaml:"port"`
	DbPath             string `yaml:"db_path"`
	NextTakingsMinutes int    `yaml:"next_takings_minutes"`
}

func LoadConfig(path string) (Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var config Config
	if err := yaml.Unmarshal(file, &config); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (c Config) Validate() error {
	portInt, err := strconv.Atoi(c.Port)
	if err != nil {
		err := errors.New("invalid port")
		return err
	}

	switch {
	case portInt <= 0 || portInt > 65535:
		err := errors.New("invalid port")
		return err
	case c.DbPath == "":
		err := errors.New("invalid db_path")
		return err
	case c.NextTakingsMinutes <= 0:
		err := errors.New("invalid next_takings_minutes")
		return err
	}
	return nil
}
