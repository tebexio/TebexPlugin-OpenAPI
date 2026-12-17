// Package funcs holds one named function per Tebex Plugin SDK operation (one per
// file), plus the registry that maps each operationId to its function and the
// shared types those functions need. The test package consumes BuildRegistry.
package funcs

import (
	"context"
	"fmt"
	"strconv"
	"sync"

	TebexPlugin "github.com/tebexio/TebexPlugin"
)

// client aliases the gen SDK client so each operation function can take it as
// `client client`.
type client = *TebexPlugin.APIClient

// SdkOperation describes one testable SDK operation: its static spec and the
// function that invokes it through the gen SDK.
type SdkOperation struct {
	OperationId string // matches the spec operationId and the config order key
	Spec        Spec

	// Do builds and executes the request via the SDK. It returns the SDK error
	// (the runner reads the captured transport for the authoritative status/body).
	Do func(ctx context.Context, client client, s *VarStore) error
}

// Spec is the static description of an operation's request and expected response.
// Registry literals fill it positionally: {HttpMethod, Endpoint, Status, Expected}.
type Spec struct {
	HttpMethod string // HTTP verb
	Endpoint   string // spec path template

	// Status is the documented success status.
	Status int

	// Expected is a zero value of the response model (for array responses, the
	// item model), or nil for operations that return no JSON body.
	Expected any
}

// Public reports whether the operation needs no secret key.
func (s Spec) Public() bool {
	return s.Endpoint == "/ping" || s.Endpoint == "/versions/{platform}"
}

// VarStore holds runtime-resolvable variables, seeded from the config's variables.
type VarStore struct {
	mu sync.RWMutex
	m  map[string]string
}

// NewVarStore returns a VarStore seeded from the given variable map.
func NewVarStore(seed map[string]string) *VarStore {
	m := make(map[string]string, len(seed))
	for k, v := range seed {
		m[k] = v
	}
	return &VarStore{m: m}
}

// Get returns a variable, or "" when it is not set.
func (s *VarStore) Get(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[key]
}

// require returns the value or an error if it is missing/empty, so a call with an
// unsatisfied path variable fails loudly instead of hitting a malformed URL.
func (s *VarStore) require(key string) (string, error) {
	v := s.Get(key)
	if v == "" {
		return "", fmt.Errorf("required variable %q is not set in config/variables or persisted state", key)
	}
	return v, nil
}

// Set stores a variable (e.g. a value persisted from a prior response).
func (s *VarStore) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
}

// int64Var reads a variable and converts it to int64 for the SDK's typed params.
func int64Var(s *VarStore, key string) (int64, error) {
	v, err := s.require(key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("variable %q=%q is not an integer: %w", key, v, err)
	}
	return n, nil
}

// optString returns the variable or def when it is not set.
func optString(s *VarStore, key, def string) string {
	if v := s.Get(key); v != "" {
		return v
	}
	return def
}
