// student_profile.go - student ID generation, exam summaries with class rank,
// and attendance percentage for the student dashboard.
package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Student IDs look like 2026-09-001: admission year, two-digit class, serial.
// Students admitted to the same class in the same year share the same prefix.
var studentIDPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|10)-\d{3,}$`)

// nextStudentID returns the next free ID for a class and year.
// The caller must hold a.mu (or be running before the server starts).
func (a *App) nextStudentID(class string, year int) string {
	n, err := strconv.Atoi(class)
	if err != nil || n < 1 || n > 10 {
		n = 0
	}
	prefix := fmt.Sprintf("%04d-%02d-", year, n)
	highest := 0
	for _, u := range a.users {
		if len(u.StudentID) > len(prefix) && u.StudentID[:len(prefix)] == prefix {
			if serial, err := strconv.Atoi(u.StudentID[len(prefix):]); err == nil && serial > highest {
				highest = serial
			}
		}
	}
	return fmt.Sprintf("%s%03d", prefix, highest+1)
}

// assignStudentIDs gives every student without a valid ID (or with a duplicate)
// a new class-based ID. It runs once at startup. Existing valid IDs never change.
func (a *App) assignStudentIDs(year int) {
	emails := make([]string, 0, len(a.users))
	for email, u := range a.users {
		if u.Role == "student" {
			emails = append(emails, email)
		}
	}
	sort.Strings(emails)
	seen := map[string]bool{}
	var fix []string
	for _, email := range emails {
		id := a.users[email].StudentID
		if studentIDPattern.MatchString(id) && !seen[id] {
			seen[id] = true
			continue
		}
		fix = append(fix, email)
	}
	for _, email := range fix {
		u := a.users[email]
		old := u.StudentID
		y := year
		if s, err := strconv.Atoi(u.Session); err == nil && s > 1990 && s < 3000 {
			y = s
		}
		u.StudentID = a.nextStudentID(u.Class, y)
		if err := a.put(u); err != nil {
			log.Printf("Could not assign student ID for %s: %v", email, err)
			continue
		}
		log.Printf("Student ID for %s changed from %q to %q", email, old, u.StudentID)
	}
}

// ExamSummary is one exam's results for a student, ready for the dashboard.
type ExamSummary struct {
	Exam      string
	Results   []ResultRecord
	Total     int
	Full      int
	Average   float64
	GPA       float64
	Failed    bool
	Rank      int
	RankOf    int
	RankLabel string // e.g. "3rd of 42"
}

func gradePoint(grade string) float64 {
	switch grade {
	case "A+":
		return 5
	case "A":
		return 4
	case "A-":
		return 3.5
	case "B":
		return 3
	case "C":
		return 2
	case "D":
		return 1
	}
	return 0
}

// averageForExam returns a student's average marks in one exam and whether they have any.
func averageForExam(u User, exam string) (float64, bool) {
	total, count := 0, 0
	for _, r := range u.Results {
		if r.Exam == exam {
			total += r.Marks
			count++
		}
	}
	if count == 0 {
		return 0, false
	}
	return float64(total) / float64(count), true
}

// classRank ranks a student among classmates (same class, and same group in
// Classes 9-10) by average marks in one exam. Equal averages share a rank.
func (a *App) classRank(u User, exam string) (rank, of int) {
	mine, ok := averageForExam(u, exam)
	if !ok {
		return 0, 0
	}
	rank = 1
	for _, other := range a.users {
		if other.Role != "student" || other.Class != u.Class || other.Group != u.Group {
			continue
		}
		avg, has := averageForExam(other, exam)
		if !has {
			continue
		}
		of++
		if avg > mine {
			rank++
		}
	}
	return rank, of
}

// examSummaries groups a student's results by exam, latest exam first.
func (a *App) examSummaries(u User) []ExamSummary {
	index := map[string]int{}
	var out []ExamSummary
	for _, r := range u.Results {
		i, ok := index[r.Exam]
		if !ok {
			i = len(out)
			index[r.Exam] = i
			out = append(out, ExamSummary{Exam: r.Exam})
		}
		out[i].Results = append(out[i].Results, r)
	}
	for i := range out {
		s := &out[i]
		points := 0.0
		for _, r := range s.Results {
			s.Total += r.Marks
			s.Full += 100
			points += gradePoint(r.Grade)
			if r.Grade == "F" {
				s.Failed = true
			}
		}
		s.Average = float64(s.Total) / float64(len(s.Results))
		if !s.Failed {
			s.GPA = points / float64(len(s.Results))
		}
		s.Rank, s.RankOf = a.classRank(u, s.Exam)
		if s.Rank > 0 {
			s.RankLabel = ordinal(s.Rank) + " of " + strconv.Itoa(s.RankOf)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return examRank(out[i].Exam) > examRank(out[j].Exam) })
	return out
}

// ordinal turns 1, 2, 3, 11 into 1st, 2nd, 3rd, 11th.
func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(n) + suffix
}

// StudentNotice is one item in the student's notification bell. Key changes
// whenever the content changes (new upload, new or edited marks), so the
// browser shows it as new again until the student opens that tab.
type StudentNotice struct {
	Key    string
	Tab    string // dashboard tab it opens: "routine" or "results"
	Icon   string
	Title  string
	Detail string
	Exam   int // index into ExamSummaries for exam results, otherwise -1
}

func studentNotices(v *View) []StudentNotice {
	var out []StudentNotice
	if v.ClassRoutinePDF != "" {
		out = append(out, StudentNotice{Key: "routine:" + v.ClassRoutinePDF, Tab: "routine", Icon: "🗓️",
			Title: "New class routine published", Detail: v.ClassRoutineUpdated, Exam: -1})
	}
	for i, e := range v.ExamSummaries {
		detail := "Total " + strconv.Itoa(e.Total) + " / " + strconv.Itoa(e.Full)
		if e.RankLabel != "" {
			detail += " · Rank " + e.RankLabel
		}
		out = append(out, StudentNotice{
			Key: fmt.Sprintf("exam:%s:%d:%d", e.Exam, len(e.Results), e.Total), Tab: "results", Icon: "📊",
			Title: "Result published: " + e.Exam, Detail: detail, Exam: i})
	}
	if v.User.ReportCardPDF != "" {
		out = append(out, StudentNotice{Key: "card:" + v.User.ReportCardPDF, Tab: "results", Icon: "📄",
			Title: "Your report card is ready", Detail: v.User.ReportCardExam, Exam: -1})
	}
	for _, rp := range v.ClassResultPDFs {
		out = append(out, StudentNotice{Key: "sheet:" + rp.FilePath, Tab: "results", Icon: "📄",
			Title: "Result sheet published", Detail: rp.Title, Exam: -1})
	}
	return out
}

// MarkRow is one subject line in the admin mark sheet.
type MarkRow struct {
	Subject, Bangla string
	Marks           string // empty when not entered yet
	Grade           string
}

// MarkSheet is one exam's marks for a student, for the admin mark-entry page.
type MarkSheet struct {
	Exam    string
	Rows    []MarkRow
	Entered int
	Total   int
	Active  bool
}

// markSheets lists every exam with one row per subject of the student's class,
// filled in with any marks already saved.
func markSheets(p User, subjects []Subject, active string) []MarkSheet {
	if active == "" {
		active = examOrder[0]
	}
	var out []MarkSheet
	for _, exam := range examOrder {
		sheet := MarkSheet{Exam: exam, Active: exam == active}
		for _, s := range subjects {
			row := MarkRow{Subject: s.Name, Bangla: s.Bangla}
			for _, r := range p.Results {
				if r.Exam == exam && r.Subject == s.Name {
					row.Marks = strconv.Itoa(r.Marks)
					row.Grade = r.Grade
					sheet.Entered++
					sheet.Total += r.Marks
				}
			}
			sheet.Rows = append(sheet.Rows, row)
		}
		out = append(out, sheet)
	}
	return out
}

// studentEmailDomain is the school domain used for auto-generated student logins.
const studentEmailDomain = "smpilot.edu.bd"

// schoolAddressCanReceiveEmail is false while @smpilot.edu.bd has no mail server:
// those addresses are login names only. Set SCHOOL_DOMAIN_EMAIL=true once the
// school has real mailboxes on its domain, and reset codes are emailed there too.
func schoolAddressCanReceiveEmail(email string) bool {
	if !strings.HasSuffix(strings.ToLower(email), "@"+studentEmailDomain) {
		return true
	}
	return os.Getenv("SCHOOL_DOMAIN_EMAIL") == "true"
}

// studentIDFor builds a student ID from admission year, class and roll: 2026, 9, 1 -> 2026-09-001.
func studentIDFor(year, class, roll int) string {
	return fmt.Sprintf("%04d-%02d-%03d", year, class, roll)
}

// studentEmailFor turns a student ID into the student's login email:
// 2026-09-001 -> 202609001@smpilot.edu.bd.
func studentEmailFor(id string) string {
	return strings.ReplaceAll(id, "-", "") + "@" + studentEmailDomain
}

// studentIDTaken says whether any account already uses this student ID.
// The caller must hold a.mu.
func (a *App) studentIDTaken(id string) bool {
	for _, u := range a.users {
		if u.StudentID == id {
			return true
		}
	}
	return false
}
