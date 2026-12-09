package mcp

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	sessionIdleTTL = 2 * time.Hour
	maxSessions    = 4096
)

// Session holds per-connection MCP protocol state without storing plaintext secrets.
type Session struct {
	ID              string
	TokenHash       string
	ProtocolVersion string
	CreatedAt       time.Time
	LastSeenAt      time.Time
}

// SessionStore manages active MCP sessions in memory.
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	nowFn    func() time.Time
}

func NewSessionStore(nowFn func() time.Time) *SessionStore {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &SessionStore{
		sessions: make(map[string]*Session),
		nowFn:    nowFn,
	}
}

func (s *SessionStore) Create(protocolVersion, tokenHash string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowFn().UTC()
	s.evictLocked(now)

	if len(s.sessions) >= maxSessions {
		var oldestID string
		var oldestTime time.Time
		for id, sess := range s.sessions {
			if oldestID == "" || sess.LastSeenAt.Before(oldestTime) {
				oldestID = id
				oldestTime = sess.LastSeenAt
			}
		}
		if oldestID != "" {
			delete(s.sessions, oldestID)
		}
	}

	sess := &Session{
		ID:              uuid.NewString(),
		TokenHash:       tokenHash,
		ProtocolVersion: protocolVersion,
		CreatedAt:       now,
		LastSeenAt:      now,
	}
	s.sessions[sess.ID] = sess
	copySess := *sess
	return &copySess
}

func (s *SessionStore) Get(id string) (*Session, bool) {
	if id == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowFn().UTC()
	sess, ok := s.sessions[id]
	if !ok {
		return nil, false
	}
	if now.Sub(sess.LastSeenAt) > sessionIdleTTL {
		delete(s.sessions, id)
		return nil, false
	}
	sess.LastSeenAt = now
	copySess := *sess
	return &copySess, true
}

func (s *SessionStore) SetTokenHash(id, tokenHash string) bool {
	if id == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowFn().UTC()
	sess, ok := s.sessions[id]
	if !ok {
		return false
	}
	if now.Sub(sess.LastSeenAt) > sessionIdleTTL {
		delete(s.sessions, id)
		return false
	}
	sess.TokenHash = tokenHash
	sess.LastSeenAt = now
	return true
}

func (s *SessionStore) Delete(id string) bool {
	if id == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.sessions[id]; !ok {
		return false
	}
	delete(s.sessions, id)
	return true
}

func (s *SessionStore) evictLocked(now time.Time) {
	for id, sess := range s.sessions {
		if now.Sub(sess.LastSeenAt) > sessionIdleTTL {
			delete(s.sessions, id)
		}
	}
}
