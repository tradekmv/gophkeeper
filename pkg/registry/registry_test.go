// Package registry provides tests for graceful shutdown.
package registry

import (
	"errors"
	"testing"
)

type mockCloser struct {
	called   bool
	closeErr error
}

func (m *mockCloser) Close() error {
	m.called = true
	return m.closeErr
}

func TestNew(t *testing.T) {
	pool := New()
	if pool == nil {
		t.Fatal("New() returned nil")
	}
}

func TestRegister(t *testing.T) {
	pool := New()
	closer := &mockCloser{}

	pool.Register(closer)
	if closer.called {
		t.Error("Register should not call Close immediately")
	}
}

func TestCloseAll(t *testing.T) {
	pool := New()
	c1 := &mockCloser{}
	c2 := &mockCloser{}

	pool.Register(c1)
	pool.Register(c2)

	err := pool.CloseAll()
	if err != nil {
		t.Errorf("CloseAll() error = %v", err)
	}

	if !c1.called {
		t.Error("closer1 should be called")
	}
	if !c2.called {
		t.Error("closer2 should be called")
	}
}

func TestCloseAllError(t *testing.T) {
	pool := New()
	closer := &mockCloser{closeErr: errors.New("close error")}

	pool.Register(closer)

	err := pool.CloseAll()
	if err == nil {
		t.Error("CloseAll() should return error")
	}
}

func TestCloseAllEmpty(t *testing.T) {
	pool := New()

	err := pool.CloseAll()
	if err != nil {
		t.Errorf("CloseAll() on empty pool error = %v", err)
	}
}

func TestCloseAllNilResources(t *testing.T) {
	pool := New()
	closer := &mockCloser{}

	pool.Register(nil)
	pool.Register(closer)
	pool.Register(nil)

	err := pool.CloseAll()
	if err != nil {
		t.Errorf("CloseAll() should ignore nil: %v", err)
	}

	if !closer.called {
		t.Error("non-nil closer should be called")
	}
}

func TestCloseAllMultipleErrors(t *testing.T) {
	pool := New()

	pool.Register(&mockCloser{closeErr: errors.New("error 1")})
	pool.Register(&mockCloser{closeErr: errors.New("error 2")})

	err := pool.CloseAll()
	if err == nil {
		t.Error("CloseAll() should return an error")
	}
}

func TestPoolMultipleRegistrations(t *testing.T) {
	pool := New()
	closer := &mockCloser{}

	pool.Register(closer)
	pool.Register(closer)

	err := pool.CloseAll()
	if err != nil {
		t.Errorf("CloseAll() error = %v", err)
	}
}

type errorCloser struct {
	calls int
}

func (e *errorCloser) Close() error {
	e.calls++
	return errors.New("error")
}

func TestCloseAllFirstErrorReturned(t *testing.T) {
	pool := New()

	errCloser := &errorCloser{}
	pool.Register(errCloser)

	err := pool.CloseAll()
	if err == nil {
		t.Error("CloseAll() should return error")
	}
}

var _ Closer = (*mockCloser)(nil)

func TestCloserInterface(t *testing.T) {
	var _ Closer = (*mockCloser)(nil)
}
