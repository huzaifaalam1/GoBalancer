package backend

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProxyUnavailableBackend(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))

	target := server.URL
	server.Close()

	b, err := NewBackend("unavailable-backend", target, 1)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	b.Proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d", rec.Code)
	}

	if b.FailedRequests.Load() != 1 {
		t.Error("expected one failed request")
	}
}

func TestProxyBackendTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusOK)
			}
		},
	))
	defer server.Close()

	b, err := NewBackend("slow-backend", server.URL, 1)
	if err != nil {
		t.Fatal(err)
	}

	transport := proxyTransport.Clone()
	transport.ResponseHeaderTimeout = 100 * time.Millisecond
	defer transport.CloseIdleConnections()

	b.Proxy.Transport = transport

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	b.Proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("expected 504, got %d", rec.Code)
	}

	if b.FailedRequests.Load() != 1 {
		t.Error("expected one failed request")
	}
}

func TestProxyClientCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	b, err := NewBackend("canceled-backend", server.URL, 1)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	b.Proxy.ServeHTTP(rec, req)

	if b.FailedRequests.Load() != 0 {
		t.Error("client cancellation should not count as a backend failure")
	}
}
