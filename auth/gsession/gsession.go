// Package gsession adapts github.com/metruzanca/gothic/session to
// auth.SessionSource.
package gsession

import (
	"net/http"

	"github.com/metruzanca/gothic/auth"
	"github.com/metruzanca/gothic/session"
)

type source struct {
	sessions *session.Manager
}

// New returns a session source backed by sessions.
func New(sessions *session.Manager) auth.SessionSource {
	return source{sessions: sessions}
}

// Session implements auth.SessionSource.
func (s source) Session(r *http.Request) auth.Session {
	if s.sessions == nil {
		return nil
	}
	sess := s.sessions.Get(r)
	if sess == nil {
		return nil
	}
	return sess
}
