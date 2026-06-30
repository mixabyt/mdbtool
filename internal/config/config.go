package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var (
	ConfigDirName     = "mdbtool"
	ConfigFileName    = "config.yaml"
	CurrentDbFileName = "state.yaml"
)

type Config struct {
	Host      string `yaml:"host"`
	Port      string `yaml:"port"`
	UserName  string `yaml:"user"`
	Password  string `yaml:"password"`
	BackupDir string `yaml:"backup_dir"`
}
type State struct {
	CurrentDatabase string `yaml:"current_database"`
}

// config.yaml path
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigDirName, ConfigFileName), nil
}

// load config.yaml
func Load() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("конфіг не знайдено (%s). Запусти `mdbtool init`", path)
	}
	if err != nil {
		return nil, fmt.Errorf("не вдалося прочитати конфіг: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("не вдалося розпарсити конфіг: %w", err)
	}
	return cfg, nil
}

// state.yaml path
func StatePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigDirName, CurrentDbFileName), nil
}

// save state.yaml
func SaveState(s *State) error {
	path, err := StatePath()
	if err != nil {
		return err
	}
	data, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Errorf("не вдалося серіалізувати стан: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("не вдалося записати стан: %w", err)
	}
	return nil
}

func LoadState() (*State, error) {
	state, err := StatePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(state)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("конфіг не знайдено (%s). Запусти `mdbtool use <dbname>`", state)
	}
	if err != nil {
		return nil, fmt.Errorf("не вдалося прочитати конфіг: %w", err)
	}
	cfg := &State{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("не вдалося розпарсити конфіг: %w", err)
	}
	return cfg, nil
}
