// password_help.go - "Forgot password" for students, teachers and School Admins.
// School logins (…@smpilot.edu.bd) cannot receive email, so the person is told
// to contact the school office and the office sees the request in the admin portal.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// PasswordRequest is one person asking the office for a new password.
type PasswordRequest struct {
	ID        string
	Email     string
	Name      string
	Role      string // student, teacher or admin (empty in older saved requests = student)
	StudentID string
	Class     string
	At        time.Time
}

// RoleLabel is the account type shown in the admin list.
func (p PasswordRequest) RoleLabel() string {
	switch p.Role {
	case "teacher":
		return "Teacher"
	case "admin":
		return "School Admin"
	}
	return "Student"
}

// AtLabel is the request time for the admin list, e.g. "6 Dec 2026, 2:40 PM".
func (p PasswordRequest) AtLabel() string {
	return p.At.Local().Format("2 Jan 2006, 3:04 PM")
}

var nineDigitID = regexp.MustCompile(`^(\d{4})(\d{2})(\d{3,})$`)

// findStudentForHelp finds a student by login email or Student ID.
// "2026-09-001", "202609001" and "202609001@smpilot.edu.bd" all find the same
// student. The caller must hold a.mu.
func (a *App) findStudentForHelp(input string) (User, bool) {
	in := strings.ToLower(strings.TrimSpace(input))
	if in == "" {
		return User{}, false
	}
	if u, ok := a.users[in]; ok && u.Role == "student" {
		return u, true
	}
	id := in
	if m := nineDigitID.FindStringSubmatch(in); m != nil {
		id = m[1] + "-" + m[2] + "-" + m[3]
	}
	for _, u := range a.users {
		if u.Role == "student" && strings.EqualFold(u.StudentID, id) {
			return u, true
		}
	}
	return User{}, false
}

// addPasswordRequest records a request, once per person: asking again only
// moves it to the top with the new time. The caller must hold a.mu.
func (a *App) addPasswordRequest(u User, now time.Time) error {
	out := []PasswordRequest{{ID: token()[:12], Email: u.Email, Name: u.Name, Role: u.Role, StudentID: u.StudentID, Class: u.Class, At: now}}
	for _, p := range a.pwRequests {
		if p.Email != u.Email {
			out = append(out, p)
		}
	}
	if len(out) > 500 {
		out = out[:500]
	}
	a.pwRequests = out
	return a.savePasswordRequests()
}

// clearPasswordRequests removes a person's requests, e.g. once the office has
// issued a temporary password. The caller must hold a.mu.
func (a *App) clearPasswordRequests(email string) {
	var out []PasswordRequest
	for _, p := range a.pwRequests {
		if p.Email != email {
			out = append(out, p)
		}
	}
	if len(out) != len(a.pwRequests) {
		a.pwRequests = out
		_ = a.savePasswordRequests()
	}
}

func (a *App) passwordRequestsFile() string {
	return filepath.Join(filepath.Dir(a.file), "password_requests.json")
}

func (a *App) loadPasswordRequests() error {
	data, err := os.ReadFile(a.passwordRequestsFile())
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	return json.Unmarshal(data, &a.pwRequests)
}

func (a *App) savePasswordRequests() error {
	return writeJSONAtomic(a.passwordRequestsFile(), a.pwRequests)
}
