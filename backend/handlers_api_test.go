package main

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// postApplication sends one online application as JSON from the given address.
func postApplication(a *App, remoteAddr string) int {
	r := httptest.NewRequest("POST", "http://school.test/api/admissions",
		strings.NewReader(`{"student":"Karim","class":"6","phone":"01711000000"}`))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = remoteAddr
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w.Code
}

// One address may send at most 3 online applications per hour; the 4th is
// refused before anything is saved. Another address is not affected, and local
// testing (127.0.0.1) is never limited.
func TestAdmissionApplicationsAreRateLimited(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if code := postApplication(a, "192.0.2.1:1234"); code != 201 {
			t.Fatalf("application %d: expected 201, got %d", i, code)
		}
	}
	if code := postApplication(a, "192.0.2.1:1234"); code != 429 {
		t.Fatalf("4th application: expected 429, got %d", code)
	}
	if len(a.admissions) != 3 {
		t.Fatalf("expected 3 saved applications, got %d", len(a.admissions))
	}
	if code := postApplication(a, "198.51.100.7:4000"); code != 201 {
		t.Fatalf("another address should not be limited, got %d", code)
	}
	for i := 0; i < 5; i++ {
		if code := postApplication(a, "127.0.0.1:5000"); code != 201 {
			t.Fatalf("local testing should never be limited, got %d", code)
		}
	}
}
