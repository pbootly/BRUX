package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Verbose     bool   `json:"verbose"`
	WorkDir     string `json:"work_dir"`
	CacheDir    string `json:"cache_dir"`
	OutputDir   string `json:"output_dir"`
	TempDir     string `json:"temp_dir"`
	MaxParallel int    `json:"max_parallel"`

	Repositories []Repository `json:"repositories"`
	DefaultRepo  string       `json:"default_repo"`

	Build BuildConfig `json:"build"`

	Dependency DependencyConfig `json:"dependency"`
}

type Repository struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Branch      string `json:"branch"`
	LocalPath   string `json:"local_path"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description"`
}

type BuildConfig struct {
	Architecture    string            `json:"architecture"`
	Jobs            int               `json:"jobs"`
	CleanAfterBuild bool              `json:"clean_after_build"`
	Environment     map[string]string `json:"environment"`
	Timeout         int               `json:"timeout_minutes"`
	KeepBuildDir    bool              `json:"keep_build_dir"`
}

type DependencyConfig struct {
	AutoInstall    bool     `json:"auto_install"`
	SkipOptional   bool     `json:"skip_optional"`
	MaxDepth       int      `json:"max_depth"`
	IgnorePackages []string `json:"ignore_packages"`
	ForceReinstall bool     `json:"force_reinstall"`
}

func Load(configPath string) (*Config, error) {
	config := DefaultConfig()

	if configPath == "" {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			configPath = filepath.Join(homeDir, ".config", "brux", "config.json")
		}
	}

	if configPath != "" && fileExists(configPath) {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}

		if err := json.Unmarshal(data, config); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
	}

	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	cacheDir := filepath.Join(homeDir, ".cache", "brux")
	workDir := filepath.Join(homeDir, ".local", "share", "brux")

	return &Config{
		Verbose:     false,
		WorkDir:     workDir,
		CacheDir:    cacheDir,
		OutputDir:   filepath.Join(workDir, "packages"),
		TempDir:     "/tmp",
		MaxParallel: 4,
		Repositories: []Repository{
			{
				Name:        "slackbuilds",
				URL:         "https://github.com/SlackBuildsOrg/slackbuilds.git",
				Branch:      "master",
				LocalPath:   filepath.Join(workDir, "repositories", "slackbuilds"),
				Enabled:     true,
				Description: "Official SlackBuilds.org repository",
			},
		},
		DefaultRepo: "slackbuilds",
		Build: BuildConfig{
			Architecture:    "x86_64",
			Jobs:            4,
			CleanAfterBuild: true,
			Environment: map[string]string{
				"ARCH":   "x86_64",
				"OUTPUT": "/tmp",
			},
			Timeout:      60,
			KeepBuildDir: false,
		},
		Dependency: DependencyConfig{
			AutoInstall:    true,
			SkipOptional:   false,
			MaxDepth:       10,
			IgnorePackages: []string{},
			ForceReinstall: false,
		},
	}
}

func (c *Config) validate() error {
	if c.WorkDir == "" {
		return fmt.Errorf("work_dir cannot be empty")
	}

	if c.MaxParallel <= 0 {
		c.MaxParallel = 1
	}

	if c.Build.Jobs <= 0 {
		c.Build.Jobs = 1
	}

	if c.Dependency.MaxDepth <= 0 {
		c.Dependency.MaxDepth = 10
	}

	dirs := []string{c.WorkDir, c.CacheDir, c.OutputDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
