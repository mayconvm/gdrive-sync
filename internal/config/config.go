package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	LocalPath           string   `yaml:"local_path"`
	DriveFolder         string   `yaml:"drive_folder"`
	SyncInterval        int      `yaml:"sync_interval"`
	WatchMode           bool     `yaml:"watch_mode"`
	ConflictResolution  string   `yaml:"conflict_resolution"`
	Direction           string   `yaml:"direction"`
	IgnorePatterns      []string `yaml:"ignore_patterns"`
}

type State struct {
	DriveFiles map[string]FileState `json:"drive_files"`
	LocalFiles map[string]FileState `json:"local_files"`
}

type FileState struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MD5          string `json:"md5"`
	ModifiedTime int64  `json:"modified_time"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	absLocalPath, err := filepath.Abs(cfg.LocalPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve local path: %w", err)
	}
	cfg.LocalPath = absLocalPath

	if cfg.SyncInterval == 0 {
		cfg.SyncInterval = 300
	}
	if cfg.ConflictResolution == "" {
		cfg.ConflictResolution = "newest"
	}
	if cfg.Direction == "" {
		cfg.Direction = "both"
	}

	return &cfg, nil
}

func LoadState(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &State{DriveFiles: make(map[string]FileState)}, nil
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var state State
	if err := yaml.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	if state.DriveFiles == nil {
		state.DriveFiles = make(map[string]FileState)
	}
	if state.LocalFiles == nil {
		state.LocalFiles = make(map[string]FileState)
	}

	return &state, nil
}

func SaveState(path string, state *State) error {
	data, err := yaml.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}