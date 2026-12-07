package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestAdmissionFileDelete(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["s"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "s"}
	ensureSeatDefaults(&a.seats)
	form := url.Values{"csrf": {"csrf"}, "action": {"admission-file-delete"}, "file_key": {"policy"}}
	if w := request(a, "POST", "/admin?tab=admissions", form, c); w.Code != 303 {
		t.Fatalf("delete failed: %d", w.Code)
	}
	if p, ok := a.seats.Files["policy"]; !ok || p != "" {
		t.Fatalf("policy should be removed, got %q", p)
	}
	ensureSeatDefaults(&a.seats)
	if a.seats.Files["policy"] != "" {
		t.Fatal("deleted file came back after defaults were applied")
	}
	if a.seats.Files["form"] == "" {
		t.Fatal("other files must stay")
	}
	form.Set("file_key", "../../etc")
	request(a, "POST", "/admin?tab=admissions", form, c)
	if _, ok := a.seats.Files["../../etc"]; ok {
		t.Fatal("unknown key accepted")
	}
}


func TestPasswordResetStopsAfterFiveWrongCodes(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["pupil@example.com"] = User{Email: "pupil@example.com", Role: "student"}
	a.resets["pupil@example.com"] = ResetCode{Code: "123456", Expires: time.Now().Add(time.Minute)}
	form := url.Values{"email": {"pupil@example.com"}, "code": {"000000"}, "password": {"NewPass123"}, "confirm": {"NewPass123"}}
	for i := 0; i < 5; i++ {
		request(a, "POST", "/reset-password", form, nil)
	}
	if _, ok := a.resets["pupil@example.com"]; ok {
		t.Fatal("reset should be cancelled after 5 wrong codes")
	}
}

func TestContactReplyReportsUnsentEmail(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["s"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	a.contacts = []ContactEnquiry{{ID: "MSG-1", SenderName: "Visitor", SenderEmail: "visitor@example.com", Subject: "Hi", Status: "Unread"}}
	c := &http.Cookie{Name: "school_session", Value: "s"}
	form := url.Values{"csrf": {"csrf"}, "action": {"contact-msg-reply"}, "msg_id": {"MSG-1"}, "reply_text": {"Thanks"}}
	request(a, "POST", "/admin?tab=contact", form, c)
	if got := a.contacts[0].EmailStatus; !strings.HasPrefix(got, "Not sent") {
		t.Fatalf("expected 'Not sent' status, got %q", got)
	}
	page := request(a, "GET", "/admin?tab=contact", nil, c).Body.String()
	if strings.Contains(page, "sent email reply") || !strings.Contains(page, "NOT sent") {
		t.Fatal("admin must be told the email was not sent")
	}
}

func TestTeacherPhotoUploadReplaceAndDelete(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.frontendDir = t.TempDir()
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["s"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	post := func(fields map[string]string, photo []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		for k, v := range fields {
			_ = mw.WriteField(k, v)
		}
		if photo != nil {
			fw, _ := mw.CreateFormFile("teacher_photo", "me.png")
			_, _ = fw.Write(photo)
		}
		_ = mw.Close()
		req := httptest.NewRequest("POST", "/admin?tab=teachers", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Origin", "http://example.com")
		req.AddCookie(&http.Cookie{Name: "school_session", Value: "s"})
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		return w
	}
	base := map[string]string{"csrf": "csrf", "action": "teacher-add", "teacher_name": "Real Teacher", "teacher_role": "Assistant teacher",
		"teacher_subject": "Physics", "teacher_qualification": "M.Sc.", "teacher_email": "real@example.com", "teacher_image": "images/teachers/sample-teacher-3.png"}
	before := len(a.teachers)
	post(base, png)
	if len(a.teachers) != before+1 {
		t.Fatal("teacher not added")
	}
	added := a.teachers[len(a.teachers)-1]
	if !added.HasUploadedPhoto() {
		t.Fatalf("expected uploaded photo, got %q", added.Image)
	}
	first := filepath.Join(a.frontendDir, added.Image)
	if _, err := os.Stat(first); err != nil {
		t.Fatal("photo file not saved")
	}
	// A file that is not an image is refused.
	if w := post(base, []byte("not an image")); !strings.Contains(w.Header().Get("Location"), "tab=teachers") {
		t.Fatal("expected redirect back to teachers tab")
	}
	if len(a.teachers) != before+1 {
		t.Fatal("invalid photo must not add a teacher")
	}
	// Replacing the photo removes the old file.
	upd := map[string]string{"csrf": "csrf", "action": "teacher-update", "teacher_id": added.ID, "teacher_name": "Real Teacher", "teacher_role": "Assistant teacher",
		"teacher_subject": "Physics", "teacher_qualification": "M.Sc.", "teacher_email": "real@example.com", "teacher_image": added.Image}
	post(upd, png)
	updated := a.teachers[len(a.teachers)-1]
	if updated.Image == added.Image || !updated.HasUploadedPhoto() {
		t.Fatalf("photo not replaced: %q", updated.Image)
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatal("old photo should be deleted after replacement")
	}
	// Deleting the teacher removes their photo.
	post(map[string]string{"csrf": "csrf", "action": "teacher-delete", "teacher_id": updated.ID}, nil)
	if _, err := os.Stat(filepath.Join(a.frontendDir, updated.Image)); !os.IsNotExist(err) {
		t.Fatal("photo should be deleted with the teacher")
	}
}

// The admin can pick a roll: year 2025, Class 9, roll 7 -> ID 2025-09-007 and
// login 202509007@smpilot.edu.bd. A taken roll is refused, and a blank roll
// takes the next free one.
func TestCreateStudentWithChosenRoll(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["adm"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "adm"}
	create := func(roll, name string) {
		request(a, "POST", "/admin?tab=students", url.Values{"csrf": {"csrf"}, "action": {"create"}, "name": {name},
			"class": {"9"}, "group": {"Science"}, "year": {"2025"}, "roll": {roll}}, c)
	}

	create("7", "Roll Seven")
	u, ok := a.users["202509007@smpilot.edu.bd"]
	if !ok || u.StudentID != "2025-09-007" || u.Session != "2025" || !u.MustChange || u.Hash == "" {
		t.Fatalf("chosen roll not used: %+v", u)
	}
	page := request(a, "GET", "/admin?tab=students", nil, c).Body.String()
	if !strings.Contains(page, "2025-09-007") || !strings.Contains(page, "202509007@smpilot.edu.bd") || !strings.Contains(page, "Temporary password:") {
		t.Fatal("ID, email and temporary password should be shown after creation")
	}

	before := len(a.users)
	create("7", "Duplicate")
	if len(a.users) != before || a.users["202509007@smpilot.edu.bd"].Name != "Roll Seven" {
		t.Fatal("a taken roll must be refused")
	}
	if page := request(a, "GET", "/admin?tab=students", nil, c).Body.String(); !strings.Contains(page, "already used") {
		t.Fatal("expected an 'already used' error")
	}

	create("", "Next Free")
	if u, ok := a.users["202509008@smpilot.edu.bd"]; !ok || u.StudentID != "2025-09-008" {
		t.Fatal("blank roll should take the next free roll (8)")
	}

	for _, bad := range []string{"0", "1000", "abc"} {
		n := len(a.users)
		create(bad, "Bad Roll")
		if len(a.users) != n {
			t.Fatalf("roll %q should be refused", bad)
		}
	}
}

// Teachers and School Admins who forget their password are sent to the office,
// like students: no email code is made and the answer never reveals whether the
// account exists. School Admin requests are shown to, and reset by, the Super
// Admin only.
func TestStaffForgotPasswordNotifiesOffice(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["farzana@smpilot.edu.bd"] = User{Email: "farzana@smpilot.edu.bd", Name: "Farzana", Role: "teacher"}
	a.users["office@smpilot.edu.bd"] = User{Email: "office@smpilot.edu.bd", Name: "Office", Role: "admin"}
	a.users["owner@smpilot.edu.bd"] = User{Email: "owner@smpilot.edu.bd", Name: "Owner", Role: "superadmin"}
	a.users["head@smpilot.edu.bd"] = User{Email: "head@smpilot.edu.bd", Name: "Head", Role: "admin"}
	a.sessions["adm"] = Session{"head@smpilot.edu.bd", "csrf", time.Now().Add(time.Hour)}
	a.sessions["sup"] = Session{"owner@smpilot.edu.bd", "csrf", time.Now().Add(time.Hour)}
	admin := &http.Cookie{Name: "school_session", Value: "adm"}
	super := &http.Cookie{Name: "school_session", Value: "sup"}

	for _, email := range []string{"farzana@smpilot.edu.bd", "office@smpilot.edu.bd", "nobody@smpilot.edu.bd"} {
		w := request(a, "POST", "/forgot-password", url.Values{"email": {email}}, nil)
		if w.Code != 303 || w.Header().Get("Location") != "/forgot-password?sent=1" {
			t.Fatalf("%s: expected redirect to the thank-you page, got %d %q", email, w.Code, w.Header().Get("Location"))
		}
	}
	if len(a.resets) != 0 {
		t.Fatal("no email code should be made")
	}
	if len(a.pwRequests) != 2 {
		t.Fatalf("expected requests for the teacher and the School Admin only, got %+v", a.pwRequests)
	}
	if page := request(a, "GET", "/forgot-password?sent=1", nil, nil).Body.String(); !strings.Contains(page, "contact the school office") {
		t.Fatal("the person should be told to contact the school office")
	}

	// A School Admin sees the teacher request but not the School Admin one.
	page := request(a, "GET", "/admin", nil, admin).Body.String()
	if !strings.Contains(page, "Farzana") || strings.Contains(page, "office@smpilot.edu.bd") {
		t.Fatal("a School Admin should see teacher requests only")
	}
	// ...and cannot reset a School Admin even with the request ID.
	var adminReq, teacherReq string
	for _, p := range a.pwRequests {
		if p.Role == "admin" {
			adminReq = p.ID
		} else {
			teacherReq = p.ID
		}
	}
	request(a, "POST", "/admin?tab=students", url.Values{"csrf": {"csrf"}, "action": {"pw-request-issue"}, "request_id": {adminReq}}, admin)
	if a.users["office@smpilot.edu.bd"].MustChange {
		t.Fatal("a School Admin must not reset another School Admin")
	}
	// The School Admin resets the teacher.
	request(a, "POST", "/admin?tab=students", url.Values{"csrf": {"csrf"}, "action": {"pw-request-issue"}, "request_id": {teacherReq}}, admin)
	if !a.users["farzana@smpilot.edu.bd"].MustChange || len(a.pwRequests) != 1 {
		t.Fatal("issuing a teacher password should work and clear the request")
	}
	if page := request(a, "GET", "/admin?tab=students", nil, admin).Body.String(); !strings.Contains(page, "Temporary password:") || !strings.Contains(page, "(Teacher)") {
		t.Fatal("expected the temporary password for the teacher")
	}

	// The Super Admin sees and resets the School Admin request.
	if page := request(a, "GET", "/admin", nil, super).Body.String(); !strings.Contains(page, "office@smpilot.edu.bd") {
		t.Fatal("the Super Admin should see School Admin requests")
	}
	request(a, "POST", "/admin?tab=students", url.Values{"csrf": {"csrf"}, "action": {"pw-request-issue"}, "request_id": {adminReq}}, super)
	if !a.users["office@smpilot.edu.bd"].MustChange || len(a.pwRequests) != 0 {
		t.Fatal("the Super Admin should reset the School Admin and clear the request")
	}
}

// Nobody can reset the Super Admin from the website, so that address gets a
// message instead of a request.
func TestSuperAdminForgotPasswordShowsMessage(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["owner@smpilot.edu.bd"] = User{Email: "owner@smpilot.edu.bd", Name: "Owner", Role: "superadmin"}
	w := request(a, "POST", "/forgot-password", url.Values{"email": {"owner@smpilot.edu.bd"}}, nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Super Admin password cannot be reset") {
		t.Fatalf("expected the Super Admin message, got %d", w.Code)
	}
	if len(a.pwRequests) != 0 || len(a.resets) != 0 {
		t.Fatal("no request or code should be made for the Super Admin")
	}
}

// A student who forgot their password is told to contact the office, and the
// office sees the request; issuing a temporary password clears it.
func TestStudentForgotPasswordNotifiesOffice(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["202609001@smpilot.edu.bd"] = User{Email: "202609001@smpilot.edu.bd", Name: "Karim", StudentID: "2026-09-001", Class: "9", Role: "student"}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["adm"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	admin := &http.Cookie{Name: "school_session", Value: "adm"}

	// Same answer for a real student (found by ID without dashes) and an unknown one.
	for _, login := range []string{"202609001", "2099-01-999"} {
		w := request(a, "POST", "/forgot-password?who=student", url.Values{"who": {"student"}, "login": {login}}, nil)
		if w.Code != 303 || w.Header().Get("Location") != "/forgot-password?who=student&sent=1" {
			t.Fatalf("%s: expected redirect to the thank-you page, got %d %q", login, w.Code, w.Header().Get("Location"))
		}
	}
	if page := request(a, "GET", "/forgot-password?who=student&sent=1", nil, nil).Body.String(); !strings.Contains(page, "contact the school office") {
		t.Fatal("student should be told to contact the school office")
	}
	if len(a.pwRequests) != 1 || a.pwRequests[0].StudentID != "2026-09-001" {
		t.Fatalf("expected one request for Karim, got %+v", a.pwRequests)
	}
	if len(a.resets) != 0 {
		t.Fatal("no email code should be made for students")
	}
	// Asking twice keeps one request.
	request(a, "POST", "/forgot-password?who=student", url.Values{"who": {"student"}, "login": {"202609001@smpilot.edu.bd"}}, nil)
	if len(a.pwRequests) != 1 {
		t.Fatal("a repeated request should not be listed twice")
	}

	// The office sees it on the Overview with a badge on the Students tab.
	page := request(a, "GET", "/admin", nil, admin).Body.String()
	if !strings.Contains(page, "forgotten their password") && !strings.Contains(page, "has forgotten") || !strings.Contains(page, "Karim") || !strings.Contains(page, `class="tab-badge"`) {
		t.Fatal("admin overview should show the request")
	}

	// Issuing a temporary password clears it.
	request(a, "POST", "/admin?tab=students", url.Values{"csrf": {"csrf"}, "action": {"reset"}, "email": {"202609001@smpilot.edu.bd"}}, admin)
	if len(a.pwRequests) != 0 || !a.users["202609001@smpilot.edu.bd"].MustChange {
		t.Fatal("issuing a temporary password should clear the request")
	}
	if page := request(a, "GET", "/admin?tab=students", nil, admin).Body.String(); !strings.Contains(page, "Temporary password:") || strings.Contains(page, `class="tab-badge"`) {
		t.Fatal("expected the temporary password and no badge")
	}

	// Dismiss works too.
	request(a, "POST", "/forgot-password?who=student", url.Values{"who": {"student"}, "login": {"2026-09-001"}}, nil)
	request(a, "POST", "/admin", url.Values{"csrf": {"csrf"}, "action": {"pw-request-dismiss"}, "request_id": {a.pwRequests[0].ID}}, admin)
	if len(a.pwRequests) != 0 {
		t.Fatal("dismiss should remove the request")
	}
}

// After merging main: a teacher photo saved earlier through the gallery uploader
// is kept (and not deleted) on edit, and changing the email moves the login.
func TestTeacherEditKeepsGalleryPhotoAndRenamesLogin(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.frontendDir = t.TempDir()
	gallery := "images/gallery/g-0123456789ab.jpg"
	_ = os.MkdirAll(filepath.Join(a.frontendDir, "images/gallery"), 0o755)
	_ = os.WriteFile(filepath.Join(a.frontendDir, gallery), []byte("x"), 0o644)
	a.teachers = []Teacher{{ID: "t1", Name: "Old", Role: "Assistant teacher", Subject: "Physics", Qualification: "M.Sc.", Email: "old@example.com", Image: gallery}}
	a.users["old@example.com"] = User{Email: "old@example.com", Name: "Old", Role: "teacher"}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["s"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "s"}
	if !a.teachers[0].HasUploadedPhoto() {
		t.Fatal("gallery photo should count as a real photo")
	}
	request(a, "POST", "/admin?tab=teachers", url.Values{"csrf": {"csrf"}, "action": {"teacher-update"}, "teacher_id": {"t1"},
		"teacher_name": {"New Name"}, "teacher_role": {"Assistant teacher"}, "teacher_subject": {"Physics"}, "teacher_qualification": {"M.Sc."},
		"teacher_email": {"new@example.com"}, "teacher_image": {gallery}, "teacher_classes": {"8"}}, c)
	if got := a.teachers[0]; got.Image != gallery || got.Name != "New Name" {
		t.Fatalf("teacher not updated correctly: %+v", got)
	}
	if _, err := os.Stat(filepath.Join(a.frontendDir, gallery)); err != nil {
		t.Fatal("gallery file must not be deleted")
	}
	if _, old := a.users["old@example.com"]; old {
		t.Fatal("old login should be renamed")
	}
	if u := a.users["new@example.com"]; u.Role != "teacher" || len(u.TeacherClasses) != 1 {
		t.Fatalf("login not moved to the new email: %+v", u)
	}
}
