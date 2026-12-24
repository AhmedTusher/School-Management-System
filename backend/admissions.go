/*
 * admissions.go
 * Class seat capacities, online admission applications, school statistics,
 * About page leadership messages, and SMTP guardian notifications
 *
 * Seat counts are stored in data/seats.json and applications in data/admissions.json
 */
package main

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ----------------------------------------------------------------
// Data models for seats, leadership quotes, stats, and results
// ----------------------------------------------------------------

/*
 * SeatConfig stores available seats per class and Class 9 group,
 * plus configurable important admission dates and downloadable policy/form files
 */
type SeatConfig struct {
	Classes map[string]int    `json:"classes"`
	Groups  map[string]int    `json:"groups"`
	Dates   map[string]string `json:"dates,omitempty"`
	Files   map[string]string `json:"files,omitempty"`
}

/*
 * LeadershipQuote represents an additional leadership quote card on about.html
 */
type LeadershipQuote struct {
	ID      string `json:"id"`
	Badge   string `json:"badge"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Message string `json:"message"`
	Image   string `json:"image"`
}

/*
 * SchoolStats holds home page counters, class routine PDFs,
 * and About page leadership portraits and quotes
 */
type SchoolStats struct {
	TotalStudents         int               `json:"totalStudents"`
	TotalTeachers         int               `json:"totalTeachers"`
	TotalStaff            int               `json:"totalStaff"`
	Established           int               `json:"established"`
	RoutinePDFs           map[string]string `json:"routinePdfs,omitempty"`
	RoutineUpdated        map[string]string `json:"routineUpdated,omitempty"` // class -> upload date
	CalendarPDF           string            `json:"calendarPdf,omitempty"`
	ChairpersonName       string            `json:"chairpersonName,omitempty"`
	ChairpersonRole       string            `json:"chairpersonRole,omitempty"`
	ChairpersonMessage    string            `json:"chairpersonMessage,omitempty"`
	ChairpersonImage      string            `json:"chairpersonImage,omitempty"`
	HeadTeacherName       string            `json:"headTeacherName,omitempty"`
	HeadTeacherRole       string            `json:"headTeacherRole,omitempty"`
	HeadTeacherMessage    string            `json:"headTeacherMessage,omitempty"`
	HeadTeacherImage      string            `json:"headTeacherImage,omitempty"`
	ExtraLeadershipQuotes []LeadershipQuote `json:"extraLeadershipQuotes,omitempty"`
	ContactPhone          string            `json:"contactPhone,omitempty"`
	ContactEmail          string            `json:"contactEmail,omitempty"`
	ContactAddress        string            `json:"contactAddress,omitempty"`
	ContactHours          string            `json:"contactHours,omitempty"`
	ContactFacebook       string            `json:"contactFacebook,omitempty"`
	ContactInstagram      string            `json:"contactInstagram,omitempty"`
}

/*
 * ContactEnquiry holds an enquiry submitted from contact.html
 */
type ContactEnquiry struct {
	ID          string `json:"id"`
	SenderName  string `json:"senderName"`
	SenderPhone string `json:"senderPhone"`
	SenderEmail string `json:"senderEmail,omitempty"`
	Subject     string `json:"subject"`
	Message     string `json:"message"`
	Status      string `json:"status"`
	SubmittedAt string `json:"submittedAt"`
	AdminReply  string `json:"adminReply,omitempty"`
	RepliedAt   string `json:"repliedAt,omitempty"`
	EmailStatus string `json:"emailStatus,omitempty"` // result of emailing the reply
}

/*
 * ResultPDFRecord represents an official result sheet PDF published by the office
 */
type ResultPDFRecord struct {
	ID          string `json:"id"`
	Exam        string `json:"exam"`
	Class       string `json:"class"`
	Title       string `json:"title"`
	FilePath    string `json:"filePath"`
	PublishedAt string `json:"publishedAt"`
}

// ----------------------------------------------------------------
// Default stats, leadership messages, and achievements
// ----------------------------------------------------------------

const (
	defaultChairpersonMsg = "Education is part of life itself. Alongside academic learning, the school aims to support students’ personal development, creativity and confidence, helping them discover their abilities.\n\nA supportive learning environment brings together study, sports, cultural activities and co-curricular opportunities. The message emphasises developing students’ physical and mental abilities through participation and care."
	defaultHeadTeacherMsg = "Science and information technology have an important place in education. The school’s website is intended to connect students, teachers, guardians and former students with information about learning, examinations, results and school activities.\n\nThe message calls for cooperation from teachers, students, guardians and the wider community to help learners become knowledgeable, responsible citizens and contribute to the country’s development."
)

/*
 * ensureLeadershipDefaults fills any missing UNO or Head Teacher fields
 */
func ensureLeadershipDefaults(st *SchoolStats) {

	if st.ChairpersonName == "" {
		st.ChairpersonName = "Ferdous Ara"
	}

	if st.ChairpersonRole == "" {
		st.ChairpersonRole = "Chairperson · Upazila Nirbahi Officer, Bancharampur"
	}

	if st.ChairpersonMessage == "" {
		st.ChairpersonMessage = defaultChairpersonMsg
	}

	if st.ChairpersonImage == "" {
		st.ChairpersonImage = "images/teachers/sample-chairperson.png"
	}

	if st.HeadTeacherName == "" {
		st.HeadTeacherName = "Mohammad Atikur Rahman"
	}

	if st.HeadTeacherRole == "" {
		st.HeadTeacherRole = "Head Teacher"
	}

	if st.HeadTeacherMessage == "" {
		st.HeadTeacherMessage = defaultHeadTeacherMsg
	}

	if st.HeadTeacherImage == "" {
		st.HeadTeacherImage = "images/teachers/sample-teacher-1.png"
	}

	if st.ContactPhone == "" {
		st.ContactPhone = "+880 1711-482910"
	}

	if st.ContactEmail == "" {
		st.ContactEmail = "office@smpilot.edu.bd"
	}

	if st.ContactAddress == "" {
		st.ContactAddress = "Bancharampur Govt. SM Pilot Model High School, Bancharampur, Brahmanbaria, Bangladesh."
	}

	if st.ContactHours == "" {
		st.ContactHours = "Sunday – Thursday, 9:00 AM – 4:00 PM (Closed Friday & Saturday)"
	}

	if st.ContactFacebook == "" || st.ContactFacebook == "https://www.facebook.com" {
		st.ContactFacebook = "https://www.facebook.com/smpilotmodelschool"
	}

	if st.ContactInstagram == "" || st.ContactInstagram == "https://www.instagram.com" {
		st.ContactInstagram = "https://www.instagram.com/smpilotmodelschool"
	}
}

func defaultStats() SchoolStats {

	st := SchoolStats{
		TotalStudents: 1850,
		TotalTeachers: 85,
		TotalStaff:    42,
		Established:   1948,
	}

	ensureLeadershipDefaults(&st)

	return st
}

func defaultAchievements() []AchievementRecord {

	return []AchievementRecord{
		{
			ID:          "ach-default-1",
			Title:       "Top in the upazila — SSC 2026",
			Category:    "SSC · 2026",
			Description: "Our school again led the upazila in SSC 2026, with a 97.89% pass rate and 14 students achieving GPA 5 (A+).",
			ImagePath:   "images/21.jpg",
		},
		{
			ID:          "ach-default-2",
			Title:       "District-level swimming achievement",
			Category:    "Swimming · 2026",
			Description: "Congratulations to Manju, second runner-up in district-level freestyle, breaststroke and backstroke events at the 2026 Summer Sports Competition.",
			ImagePath:   "images/4.jpg",
		},
		{
			ID:          "ach-default-3",
			Title:       "Book Reading Programme · 2026",
			Category:    "Academics · 2026",
			Description: "Upazila-level results of the 2026 Book Reading Programme. Congratulations to our four award winners: Md. Akib Ahmed (1st, Group B), Sujoy Saha Mugdha (2nd, Group A), Abdullah Al Alvi (3rd, Group A), and Tasnim Haque Marzia (4th, Group A).",
			ImagePath:   "images/24.jpg",
		},
		{
			ID:          "ach-default-4",
			Title:       "District chess runner-up · 2026",
			Category:    "Sports · 2026",
			Description: "Jubayer earned runner-up at district level in the Class 9–10 chess group of the 2026 Summer Sports Competition.",
			ImagePath:   "images/23.jpg",
		},
		{
			ID:          "ach-default-5",
			Title:       "First place in science & innovation",
			Category:    "Innovation · 2026",
			Description: "Our school won first place in the “Startup, Science Project and Innovation Idea Showcasing” programme organised by the Secondary and Higher Education Division, Bancharampur, Brahmanbaria.",
			ImagePath:   "images/22.jpg",
		},
	}
}

// ----------------------------------------------------------------
// Online admission application model & SMTP guardian notifications
// ----------------------------------------------------------------

/*
 * AdmissionApplication holds one online application submitted from admission-form.html
 */
type AdmissionApplication struct {
	ID                  string `json:"id"`
	StudentName         string `json:"student"`
	StudentBangla       string `json:"studentBangla"`
	Class               string `json:"class"`
	Group               string `json:"group"`
	DOB                 string `json:"dob"`
	BirthRegistration   string `json:"birthRegistration"`
	Gender              string `json:"gender"`
	FatherName          string `json:"father"`
	MotherName          string `json:"mother"`
	GuardianName        string `json:"guardian"`
	Relationship        string `json:"relationship"`
	GuardianPhone       string `json:"phone"`
	GuardianEmail       string `json:"email"`
	GuardianNID         string `json:"guardianNid"`
	Address             string `json:"address"`
	PermanentAddress    string `json:"permanentAddress"`
	District            string `json:"district"`
	Upazila             string `json:"upazila"`
	PreviousSchool      string `json:"previousSchool"`
	PreviousResult      string `json:"previousResult"`
	PreviousRoll        string `json:"previousRoll"`
	Category            string `json:"category"`
	CategoryEvidence    string `json:"categoryEvidence"`
	StudentPhoto        string `json:"studentPhoto"`
	TransferCertificate string `json:"transferCertificate"`
	AcademicCertificate string `json:"academicCertificate"`
	Status              string `json:"status"`
	SubmittedAt         string `json:"submittedAt"`
	NotifiedAt          string `json:"notifiedAt,omitempty"`
	NotificationText    string `json:"notificationText,omitempty"`
	EmailStatus         string `json:"emailStatus,omitempty"` // result of emailing the guardian
}

/*
 * smtpConfig holds optional sender credentials from env vars or data/smtp.json
 */
type smtpConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
	User string `json:"user"`
	Pass string `json:"pass"`
}

func (a *App) loadSMTPConfig() smtpConfig {

	cfg := smtpConfig{
		Host: strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port: strings.TrimSpace(os.Getenv("SMTP_PORT")),
		User: strings.TrimSpace(os.Getenv("SMTP_USER")),
		Pass: strings.ReplaceAll(strings.TrimSpace(os.Getenv("SMTP_PASS")), " ", ""),
	}

	// fallback to local data/smtp.json if env vars are not set
	if cfg.Host == "" || cfg.User == "" || cfg.Pass == "" {
		p := filepath.Join(filepath.Dir(a.file), "smtp.json")

		if raw, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(raw, &cfg)
			cfg.Pass = strings.ReplaceAll(strings.TrimSpace(cfg.Pass), " ", "")
		}
	}

	if cfg.Port == "" {
		cfg.Port = "587"
	}

	return cfg
}

// errEmailNotConfigured means no sender account is set up, so nothing was sent.
var errEmailNotConfigured = errors.New("email is not set up on the server")

// emailConfigured says whether a sender account (SMTP) is set up.
func (a *App) emailConfigured() bool {
	cfg := a.loadSMTPConfig()
	return cfg.Host != "" && cfg.User != "" && cfg.Pass != ""
}

/*
 * sendSchoolEmail sends one plain-text email. It returns errEmailNotConfigured
 * (after logging the message) when no SMTP account is set up. It gives up after
 * about 30 seconds, so a slow mail server cannot hang the caller.
 */
func (a *App) sendSchoolEmail(to, subject, bodyText string) error {

	to = strings.TrimSpace(to)
	if to == "" {
		return nil
	}

	cfg := a.loadSMTPConfig()

	if cfg.Host == "" || cfg.User == "" || cfg.Pass == "" {
		log.Printf("[EMAIL-NOT-SENT -> %s] email is not set up. Subject: %s", to, subject)
		return errEmailNotConfigured
	}

	msg := "From: Bancharampur Govt. SM Pilot Model High School <" + cfg.User + ">\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
		"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		strings.ReplaceAll(bodyText, "\n", "\r\n") + "\r\n"

	err := sendSMTP(cfg, to, []byte(msg))
	if err != nil {
		log.Printf("[EMAIL-ERROR -> %s] %v", to, err)
	} else {
		log.Printf("[EMAIL-SENT -> %s] Subject: %s", to, subject)
	}
	return err
}

// sendSMTP delivers one message with connection and overall time limits.
// Port 465 uses TLS from the start; other ports (usually 587) use STARTTLS.
func sendSMTP(cfg smtpConfig, to string, msg []byte) error {
	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	tlsCfg := &tls.Config{ServerName: cfg.Host}
	dialer := &net.Dialer{Timeout: 10 * time.Second}

	var conn net.Conn
	var err error
	if cfg.Port == "465" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("could not reach mail server %s: %w", addr, err)
	}
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()

	if cfg.Port != "465" {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("mail server does not support STARTTLS")
		}
		if err := c.StartTLS(tlsCfg); err != nil {
			return err
		}
	}
	if err := c.Auth(smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)); err != nil {
		return fmt.Errorf("login to mail server failed (check the email address and app password): %w", err)
	}
	if err := c.Mail(cfg.User); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("recipient refused: %w", err)
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// emailStatusText turns a send result into a short status for the admin panel.
func emailStatusText(err error, at time.Time) string {
	switch {
	case err == nil:
		return "Sent " + at.Format("2006-01-02 15:04")
	case errors.Is(err, errEmailNotConfigured):
		return "Not sent: email is not set up on the server"
	default:
		return "Failed: " + err.Error()
	}
}

/*
 * notifyAdmissionGuardian sends approval or rejection updates to guardian phone and email
 */
func (a *App) notifyAdmissionGuardian(app *AdmissionApplication) {

	msg := ""
	subject := "Bancharampur Govt. SM Pilot Model High School — Admission Application " + app.ID + " (" + app.Status + ")"

	if app.Status == "Approved" {
		msg = "Dear " + app.GuardianName + ",\n\nCongratulations! The admission application (" + app.ID + ") for " + app.StudentName + " (Class " + app.Class + ") at Bancharampur Govt. SM Pilot Model High School has been APPROVED.\n\nPlease visit the school office with the student's original birth registration certificate and academic documents to complete admission.\n\nRegards,\nOffice of the Headmaster\nBancharampur Govt. SM Pilot Model High School"
	} else if app.Status == "Rejected" {
		msg = "Dear " + app.GuardianName + ",\n\nRegarding admission application " + app.ID + " for " + app.StudentName + " (Class " + app.Class + ") at Bancharampur Govt. SM Pilot Model High School: we are unable to approve the application at this time.\n\nPlease contact the school office if you have any questions.\n\nRegards,\nOffice of the Headmaster\nBancharampur Govt. SM Pilot Model High School"
	} else {
		return
	}

	app.NotifiedAt = time.Now().Format("2006-01-02 15:04")
	app.NotificationText = strings.ReplaceAll(msg, "\n\n", " ")

	// No SMS service is connected; the admin can use the "SMS Guardian" button.
	log.Printf("[SMS-NOT-SENT -> %s] no SMS service is connected", app.GuardianPhone)

	app.EmailStatus = ""
	if app.GuardianEmail == "" {
		return
	}
	if !a.emailConfigured() {
		app.EmailStatus = emailStatusText(errEmailNotConfigured, time.Now())
		return
	}
	app.EmailStatus = "Sending…"
	go func(id, to, subj, body string) {
		status := emailStatusText(a.sendSchoolEmail(to, subj, body), time.Now())
		a.mu.Lock()
		defer a.mu.Unlock()
		for i := range a.admissions {
			if a.admissions[i].ID == id {
				a.admissions[i].EmailStatus = status
				_ = a.saveAdmissions()
				break
			}
		}
	}(app.ID, app.GuardianEmail, subject, msg)
}

// ----------------------------------------------------------------
// Default seat counts & JSON file persistence helpers
// ----------------------------------------------------------------

func ensureSeatDefaults(s *SeatConfig) {

	if s.Dates == nil {
		s.Dates = map[string]string{}
	}

	if s.Dates["open"] == "" {
		s.Dates["open"] = "15 Nov 2026"
	}

	if s.Dates["deadline"] == "" {
		s.Dates["deadline"] = "15 Dec 2026"
	}

	if s.Dates["exam"] == "" {
		s.Dates["exam"] = "22 Dec 2026"
	}

	if s.Dates["results"] == "" {
		s.Dates["results"] = "28 Dec 2026"
	}

	if s.Dates["classes"] == "" {
		s.Dates["classes"] = "01 Jan 2027"
	}

	for _, oldCls := range []string{"1", "2", "3", "4", "5"} {
		delete(s.Classes, oldCls)
	}

	if s.Files == nil {
		s.Files = map[string]string{}
	}

	// A key that was never set gets the built-in file. A key set to "" means
	// the admin deleted that file, so it stays empty and the page hides its buttons.
	for key, def := range defaultAdmissionFiles {
		if _, ok := s.Files[key]; !ok {
			s.Files[key] = def
		}
	}
}

var defaultAdmissionFiles = map[string]string{
	"policy":     "downloads/admission-policy-2027.pdf",
	"prospectus": "downloads/admission-prospectus.html",
	"form":       "downloads/application-form.html",
}

// AdmissionFileRow is one row of the admin "Admission Policy & Printable Form Files" card.
type AdmissionFileRow struct {
	Key, Label, Field, Path, Status string
}

func admissionFileRows(s SeatConfig) []AdmissionFileRow {
	rows := []AdmissionFileRow{
		{Key: "policy", Label: "Admission Policy", Field: "policy_file"},
		{Key: "prospectus", Label: "Admission Prospectus", Field: "prospectus_file"},
		{Key: "form", Label: "Blank Application Form", Field: "form_file"},
	}
	for i := range rows {
		rows[i].Path = s.Files[rows[i].Key]
		switch {
		case rows[i].Path == "":
			rows[i].Status = "Removed"
		case strings.HasPrefix(rows[i].Path, "downloads/results/"):
			rows[i].Status = "Uploaded"
		default:
			rows[i].Status = "Default file"
		}
	}
	return rows
}

func defaultSeats() SeatConfig {

	groups := map[string]int{
		"science":    5,
		"humanities": 3,
		"business":   0,
	}

	s := SeatConfig{
		Classes: map[string]int{
			"6":  40,
			"7":  15,
			"8":  0,
			"9":  groups["science"] + groups["humanities"] + groups["business"],
			"10": 5,
		},
		Groups: groups,
	}

	ensureSeatDefaults(&s)
	return s
}

func (a *App) seatsFile() string {
	return filepath.Join(filepath.Dir(a.file), "seats.json")
}

func (a *App) admissionsFile() string {
	return filepath.Join(filepath.Dir(a.file), "admissions.json")
}

func (a *App) achievementsFile() string {
	return filepath.Join(filepath.Dir(a.file), "achievements.json")
}

func (a *App) statsFile() string {
	return filepath.Join(filepath.Dir(a.file), "stats.json")
}

func (a *App) resultPDFsFile() string {
	return filepath.Join(filepath.Dir(a.file), "result_pdfs.json")
}

func (a *App) contactsFile() string {
	return filepath.Join(filepath.Dir(a.file), "contacts.json")
}

/*
 * loadAdmissions reads seats, admission applications, achievements, stats, result PDFs, and contact messages
 */
func (a *App) loadAdmissions() error {

	// load class seat capacities
	if data, err := os.ReadFile(a.seatsFile()); err == nil {
		if err = json.Unmarshal(data, &a.seats); err != nil {
			return err
		}
	} else if os.IsNotExist(err) {
		a.seats = defaultSeats()
	} else {
		return err
	}

	if a.seats.Classes == nil || a.seats.Groups == nil {
		a.seats = defaultSeats()
	}

	ensureSeatDefaults(&a.seats)

	// load submitted admission applications
	if data, err := os.ReadFile(a.admissionsFile()); err == nil {
		if err = json.Unmarshal(data, &a.admissions); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	// load achievements list
	if data, err := os.ReadFile(a.achievementsFile()); err == nil {
		if err = json.Unmarshal(data, &a.achievements); err != nil {
			return err
		}
	} else if os.IsNotExist(err) {
		a.achievements = defaultAchievements()
		_ = a.saveAchievements()
	} else {
		return err
	}

	// load school statistics and leadership defaults
	if data, err := os.ReadFile(a.statsFile()); err == nil {
		if err = json.Unmarshal(data, &a.stats); err != nil {
			return err
		}
	} else if os.IsNotExist(err) {
		a.stats = defaultStats()
	} else {
		return err
	}

	if a.stats.Established == 0 {
		a.stats = defaultStats()
	}

	ensureLeadershipDefaults(&a.stats)

	// load result PDFs metadata
	if data, err := os.ReadFile(a.resultPDFsFile()); err == nil {
		if err = json.Unmarshal(data, &a.resultPDFs); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	// load visitor contact messages
	if data, err := os.ReadFile(a.contactsFile()); err == nil {
		if err = json.Unmarshal(data, &a.contacts); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	return nil
}

func (a *App) saveContacts() error {
	return writeJSONAtomic(a.contactsFile(), a.contacts)
}

func (a *App) saveResultPDFs() error {
	return writeJSONAtomic(a.resultPDFsFile(), a.resultPDFs)
}

func (a *App) saveStats() error {
	return writeJSONAtomic(a.statsFile(), a.stats)
}

func (a *App) saveSeats() error {
	return writeJSONAtomic(a.seatsFile(), a.seats)
}

func (a *App) saveAdmissions() error {
	return writeJSONAtomic(a.admissionsFile(), a.admissions)
}

func (a *App) saveAchievements() error {
	return writeJSONAtomic(a.achievementsFile(), a.achievements)
}

/*
 * writeJSONAtomic writes formatted JSON to a temp file and renames it into place
 */
func writeJSONAtomic(target string, v any) error {

	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return err
	}

	name := f.Name()
	defer os.Remove(name)

	if _, err = f.Write(data); err != nil {
		_ = f.Close()
		return err
	}

	if err = f.Close(); err != nil {
		return err
	}

	return os.Rename(name, target)
}
