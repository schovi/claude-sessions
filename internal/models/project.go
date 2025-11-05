package models

// Project represents a project with its associated Claude sessions
type Project struct {
	Path         string
	EncodedName  string
	SessionCount int
	Sessions     []*Session
}

// AddSession adds a session to the project and updates the session count
func (p *Project) AddSession(session *Session) {
	p.Sessions = append(p.Sessions, session)
	p.SessionCount = len(p.Sessions)
}
