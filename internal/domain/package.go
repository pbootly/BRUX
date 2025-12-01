package domain

import (
	"time"
)

type Package struct {
	Name          string            `json:"name"`
	Version       string            `json:"version"`
	Category      string            `json:"category"`
	Description   string            `json:"description"`
	Homepage      string            `json:"homepage"`
	Download      []string          `json:"download"`
	DownloadX64   []string          `json:"download_x86_64,omitempty"`
	MD5Sum        []string          `json:"md5sum"`
	MD5SumX64     []string          `json:"md5sum_x86_64,omitempty"`
	Requires      []string          `json:"requires"`
	Maintainer    string            `json:"maintainer"`
	Email         string            `json:"email"`
	Tags          []string          `json:"tags,omitempty"`
	SlackBuildURL string            `json:"slackbuild_url"`
	InfoFileURL   string            `json:"info_file_url"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

type BuildInfo struct {
	Package     *Package  `json:"package"`
	BuildPath   string    `json:"build_path"`
	OutputPath  string    `json:"output_path"`
	Status      string    `json:"status"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	BuildLog    string    `json:"build_log"`
	ErrorLog    string    `json:"error_log"`
	Environment []string  `json:"environment"`
}

type Dependency struct {
	Name     string `json:"name"`
	Version  string `json:"version,omitempty"`
	Optional bool   `json:"optional"`
	Type     string `json:"type"`
}

type Repository struct {
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Branch      string    `json:"branch"`
	LocalPath   string    `json:"local_path"`
	LastSync    time.Time `json:"last_sync"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
}
