package main

import (
	"path/filepath"
	"testing"
)

func TestNextStudentIDIsClassBasedAndUnique(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := a.nextStudentID("9", 2026); got != "2026-09-001" {
		t.Fatalf("got %s", got)
	}
	a.users["x@example.com"] = User{Email: "x@example.com", Role: "student", Class: "9", StudentID: "2026-09-004"}
	if got := a.nextStudentID("9", 2026); got != "2026-09-005" {
		t.Fatalf("got %s", got)
	}
	if got := a.nextStudentID("10", 2026); got != "2026-10-001" {
		t.Fatalf("got %s", got)
	}
}

func TestAssignStudentIDsFixesOldAndDuplicateIDs(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["a@example.com"] = User{Email: "a@example.com", Role: "student", Class: "6", StudentID: "2026-06-001"}
	a.users["b@example.com"] = User{Email: "b@example.com", Role: "student", Class: "6", StudentID: "2026-06-001"}
	a.users["c@example.com"] = User{Email: "c@example.com", Role: "student", Class: "9", StudentID: "901", Session: "2025"}
	a.assignStudentIDs(2026)
	if a.users["a@example.com"].StudentID != "2026-06-001" {
		t.Fatal("valid ID was changed")
	}
	if a.users["b@example.com"].StudentID != "2026-06-002" {
		t.Fatalf("duplicate not fixed: %s", a.users["b@example.com"].StudentID)
	}
	if a.users["c@example.com"].StudentID != "2025-09-001" {
		t.Fatalf("old ID not migrated: %s", a.users["c@example.com"].StudentID)
	}
}

func TestExamSummariesRankAndGPA(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	mk := func(email string, ct, annual int) User {
		u := User{Email: email, Role: "student", Class: "7", Results: []ResultRecord{
			{"Class Test", "Bangla", ct, gradeForMarks(ct)},
			{"Annual Examination", "Bangla", annual, gradeForMarks(annual)},
			{"Annual Examination", "English", annual, gradeForMarks(annual)},
		}}
		a.users[email] = u
		return u
	}
	me := mk("me@example.com", 90, 70)
	mk("top@example.com", 50, 95)
	mk("tie@example.com", 90, 30)
	a.users["other-class@example.com"] = User{Email: "other-class@example.com", Role: "student", Class: "8", Results: []ResultRecord{{"Annual Examination", "Bangla", 99, "A+"}}}

	s := a.examSummaries(me)
	if len(s) != 2 || s[0].Exam != "Annual Examination" || s[1].Exam != "Class Test" {
		t.Fatalf("wrong exam order: %+v", s)
	}
	if s[0].Total != 140 || s[0].Full != 200 || s[0].RankLabel != "2nd of 3" || s[0].GPA != 4 {
		t.Fatalf("annual summary wrong: %+v", s[0])
	}
	if s[1].RankLabel != "1st of 3" {
		t.Fatalf("tied rank wrong: %s", s[1].RankLabel)
	}
	if tie := a.examSummaries(a.users["tie@example.com"]); !tie[0].Failed || tie[0].GPA != 0 {
		t.Fatal("a failed subject should give GPA 0")
	}
}
