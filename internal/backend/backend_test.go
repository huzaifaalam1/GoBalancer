/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/backend/backend_test.go
 *
 * Description: Tests backend behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package backend

import "testing"

/*
 * TestNewBackend: Verify constructor identity, weight, proxy, initial health and zero request count.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestNewBackend(t *testing.T) {
	// b: backend under consideration; err: error returned by the operation.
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

/*
 * TestNewBackendInvalidURL: Verify invalid backend addresses are rejected.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestNewBackendInvalidURL(t *testing.T) {
	// err: error returned by the operation.
	_, err := NewBackend("backend-1", "invalid-url", 1)

	if err == nil {
		t.Error("expected an invalid URL error")
	}
}

/*
 * TestNewBackendInvalidWeight: Verify a nonpositive weight is rejected.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestNewBackendInvalidWeight(t *testing.T) {
	// err: error returned by the operation.
	_, err := NewBackend(
		"backend-1",
		"http://localhost:8081",
		0,
	)

	if err == nil {
		t.Error("expected an invalid weight error")
	}
}
