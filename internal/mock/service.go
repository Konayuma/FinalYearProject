// Package mock simulates the application boundary without network or customer access.
package mock

import (
	"context"
	"sync"
)

const Control = "control"

type Checks struct {
	Denied bool `json:"target_denied"`
	Served bool `json:"control_served"`
}
type Adapter interface {
	Apply(context.Context, string) error
	Verify(context.Context, string) (Checks, error)
}
type Service struct {
	mu         sync.RWMutex
	restricted map[string]bool
	fault      string
}

func New(fault string) *Service { return &Service{restricted: map[string]bool{}, fault: fault} }
func (s *Service) Apply(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.restricted[id] = true
	return nil
}

// Serve is shared by the mock login/wallet endpoints and verification probes.
func (s *Service) Serve(id, directive string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id == Control && s.fault == "control" {
		return false
	}
	return directive != "block" && (!s.restricted[id] || s.fault == "target")
}
func (s *Service) Verify(ctx context.Context, id string) (Checks, error) {
	return Checks{!s.Serve(id, "allow"), s.Serve(Control, "allow")}, ctx.Err()
}
