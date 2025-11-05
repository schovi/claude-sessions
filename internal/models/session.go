package models

import "time"

// Session represents a single Claude session with all its metadata
type Session struct {
	UUID           string
	Title          string
	LeafUUID       string
	ProjectPath    string
	CreatedAt      time.Time
	LastModifiedAt time.Time
	MessageCount   int
	Cwd            string
	GitBranch      string
	Version        string
	IsCorrupted    bool
	IsBlank        bool
	FilePath       string
}
