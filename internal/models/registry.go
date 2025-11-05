package models

import "sync"

// Registry provides fast lookup for projects and sessions
type Registry struct {
	mu               sync.RWMutex
	projectsByPath   map[string]*Project
	sessionsByUUID   map[string]*Session
	projectsInOrder  []*Project
}

// NewRegistry creates a new empty registry
func NewRegistry() *Registry {
	return &Registry{
		projectsByPath:  make(map[string]*Project),
		sessionsByUUID:  make(map[string]*Session),
		projectsInOrder: make([]*Project, 0),
	}
}

// AddProject adds a project to the registry and indexes all its sessions
func (r *Registry) AddProject(project *Project) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.projectsByPath[project.Path] = project
	r.projectsInOrder = append(r.projectsInOrder, project)

	// Index all sessions in this project
	for _, session := range project.Sessions {
		r.sessionsByUUID[session.UUID] = session
	}
}

// GetProjectByPath retrieves a project by its filesystem path
func (r *Registry) GetProjectByPath(path string) *Project {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.projectsByPath[path]
}

// GetSessionByUUID retrieves a session by its UUID
func (r *Registry) GetSessionByUUID(uuid string) *Session {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.sessionsByUUID[uuid]
}

// GetAllProjects returns all projects in the order they were added
func (r *Registry) GetAllProjects() []*Project {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy to prevent external modification
	projects := make([]*Project, len(r.projectsInOrder))
	copy(projects, r.projectsInOrder)
	return projects
}

// TotalSessions returns the total number of sessions across all projects
func (r *Registry) TotalSessions() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.sessionsByUUID)
}

// TotalProjects returns the total number of projects
func (r *Registry) TotalProjects() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.projectsByPath)
}
