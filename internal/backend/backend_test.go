package backend

import "testing"

func TestNewBackend(t *testing.T) {
	b, err := NewBackend(
		"backend-1",
		"http://localhost:8081",
		4,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if b.Name != "backend-1" {
		t.Errorf("unexpected name: %s", b.Name)
	}

	if b.Weight != 4 {
		t.Errorf("unexpected weight: %d", b.Weight)
	}

	if !b.Healthy.Load() {
		t.Error("backend should initially be healthy")
	}

	if b.Proxy == nil {
		t.Error("reverse proxy was not initialized")
	}

	if b.TotalRequests.Load() != 0 {
		t.Error("request count should initially be zero")
	}
}

func TestNewBackendInvalidURL(t *testing.T) {
	_, err := NewBackend("backend-1", "invalid-url", 1)

	if err == nil {
		t.Error("expected an invalid URL error")
	}
}

func TestNewBackendInvalidWeight(t *testing.T) {
	_, err := NewBackend(
		"backend-1",
		"http://localhost:8081",
		0,
	)

	if err == nil {
		t.Error("expected an invalid weight error")
	}
}
