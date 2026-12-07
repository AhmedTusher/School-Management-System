package main

import (
	"math/rand/v2"
	"time"
)

// sampleAttendance makes demo attendance (July-November 2026) for students who
// have no real records yet. The page labels it as demo data. A fixed seed keeps
// it stable between page reloads.
func sampleAttendance(subjects []Subject) []AttendanceRecord {
	rng := rand.New(rand.NewPCG(27, 2026))
	var records []AttendanceRecord
	for i, subject := range subjects {
		start := time.Date(2026, time.November, 30, 12, 0, 0, 0, time.UTC)
		// Each subject meets on about four school days a week.
		for date := start; date.Month() >= time.July && date.Year() == 2026; date = date.AddDate(0, 0, -1) {
			if date.Weekday() == time.Friday || date.Weekday() == time.Saturday {
				continue
			}
			if (date.YearDay()+i)%5 == 0 {
				continue
			}
			status := "present"
			if rng.IntN(10) < 1 {
				status = "absent"
			}
			records = append(records, AttendanceRecord{Date: date.Format("2006-01-02"), Subject: subject.Name, Status: status})
		}
	}
	return records
}

// ensureDemoResults gives the demo student sample marks for three exams so the
// Exam results tab has something to show. Runs only with SEED_DEMO=true.
func (a *App) ensureDemoResults() {
	a.mu.Lock()
	defer a.mu.Unlock()
	st, ok := a.users["student@smpilot.edu.bd"]
	if !ok || st.Role != "student" || len(st.Results) > 0 {
		return
	}
	rng := rand.New(rand.NewPCG(9, 2026))
	for _, exam := range []string{"Class Test", "Half-Yearly Examination", "Annual Examination"} {
		for _, s := range subjectsFor(st) {
			marks := 55 + rng.IntN(44)
			st.Results = append(st.Results, ResultRecord{Exam: exam, Subject: s.Name, Marks: marks, Grade: gradeForMarks(marks)})
		}
	}
	_ = a.put(st)
}
