package wif

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
)

const (
	maxRefreshMargin = 300.0
	hardFloor        = 10.0
)

// flight is one exchange shared by every caller that needed a token while it ran.
type flight struct {
	done chan struct{}
	err  error
}

// tokenManager holds one client's access token in memory and refreshes it lazily. Safe for concurrent use.
type tokenManager struct {
	exchanger *exchanger

	mu        sync.Mutex
	token     string
	expiresAt float64
	lifetime  float64
	flight    *flight
}

func newTokenManager(exchanger *exchanger) *tokenManager {
	return &tokenManager{exchanger: exchanger}
}

// get returns a token, refreshing it inside the refresh margin. Every caller waits on the one in-flight refresh;
// ctx bounds only this caller's wait, never the refresh the others share.
func (m *tokenManager) get(ctx context.Context) (string, error) {
	for {
		m.mu.Lock()
		token, remaining, err := m.current()
		if err != nil {
			m.mu.Unlock()
			return "", err
		}
		if token != "" && remaining >= math.Max(m.margin(), hardFloor) {
			m.mu.Unlock()
			return token, nil
		}
		f := m.flight
		if f == nil {
			f = &flight{done: make(chan struct{})}
			m.flight = f
			go m.refresh(context.WithoutCancel(ctx), f)
		}
		m.mu.Unlock()

		select {
		case <-f.done:
		case <-ctx.Done():
			return "", ctx.Err()
		}

		m.mu.Lock()
		token, remaining, err = m.current()
		m.mu.Unlock()
		if err != nil {
			return "", err
		}
		if f.err == nil {
			// Any unexpired token right after a refresh, even one shorter than the margin or floor; it is gone
			// only if another call dropped it after a 401 meanwhile, and then we go again.
			if token != "" && remaining > 0 {
				return token, nil
			}
			continue
		}
		if token != "" && remaining > hardFloor {
			// Soft failure: the old token is still good for a while.
			return token, nil
		}
		return "", f.err
	}
}

// peek returns the cached token if it is still above the hard floor; it never refreshes.
func (m *tokenManager) peek() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	token, remaining, err := m.current()
	if err != nil || remaining <= hardFloor {
		return ""
	}
	return token
}

// invalidate drops the cached token, but only if it is still the one that was rejected.
func (m *tokenManager) invalidate(token string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token == token {
		m.token = ""
	}
}

// current is called with mu held.
func (m *tokenManager) current() (string, float64, error) {
	if m.token == "" {
		return "", 0, nil
	}
	at, err := now()
	if err != nil {
		return "", 0, err
	}
	return m.token, m.expiresAt - at, nil
}

func (m *tokenManager) margin() float64 {
	return math.Min(maxRefreshMargin, m.lifetime/2)
}

func (m *tokenManager) refresh(ctx context.Context, f *flight) {
	defer func() {
		m.mu.Lock()
		m.flight = nil
		m.mu.Unlock()
		close(f.done)
	}()
	started, err := now()
	if err != nil {
		f.err = err
		return
	}
	result, err := m.exchanger.exchange(ctx)
	if err != nil {
		f.err = err
		m.mu.Lock()
		token, remaining, clockErr := m.current()
		m.mu.Unlock()
		var wifErr *Error
		if clockErr == nil && token != "" && remaining > hardFloor && errors.As(err, &wifErr) {
			logger().Warn(fmt.Sprintf("ElevenLabs WIF token refresh failed (%s); using the current token", wifErr.Category))
		}
		return
	}
	m.mu.Lock()
	m.token = result.accessToken
	m.expiresAt = started + result.expiresIn
	m.lifetime = result.expiresIn
	m.mu.Unlock()
	logger().Debug(fmt.Sprintf("ElevenLabs WIF exchange succeeded: scope=%s expires_in=%d", result.scope, int(result.expiresIn)))
}
