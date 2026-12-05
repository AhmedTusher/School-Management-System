package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func request(a *App, method, path string, form url.Values, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://school.test"+path, strings.NewReader(form.Encode()))
	if method == "POST" {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", "http://school.test")
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestStudentLoginLifecycle(t *testing.T) {
	file := filepath.Join(t.TempDir(), "accounts.json")
	a, err := newApp(file)
	if err != nil {
		t.Fatal(err)
	}
	u := User{Email: "student@example.com", Name: "Test student", Role: "student", Class: "6", StudentID: "6001", MustChange: true}
	setPassword(&u, "temporary-pass-123")
	if err = a.put(u); err != nil {
		t.Fatal(err)
	}
	if got := request(a, "GET", "/student", nil, nil); got.Header().Get("Location") != "/login" {
		t.Fatal("dashboard accessible without login")
	}
	login := request(a, "POST", "/login", url.Values{"email": {u.Email}, "password": {"temporary-pass-123"}}, nil)
	if login.Header().Get("Location") != "/change-password" {
		t.Fatal("first login must change password")
	}
	c := login.Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie flags missing")
	}
	if got := request(a, "GET", "/student", nil, c); got.Header().Get("Location") != "/change-password" {
		t.Fatal("first login bypass")
	}
	s := a.sessions[c.Value]
	form := url.Values{"current": {"temporary-pass-123"}, "password": {"NewPass8"}, "confirm": {"NewPass8"}}
	if got := request(a, "POST", "/change-password", form, c); got.Code != 403 {
		t.Fatal("CSRF accepted")
	}
	form.Set("csrf", s.CSRF)
	changed := request(a, "POST", "/change-password", form, c)
	if changed.Header().Get("Location") != "/student" {
		t.Fatalf("change failed: %s", changed.Body.String())
	}
	fresh := changed.Result().Cookies()[0]
	if got := request(a, "GET", "/student", nil, fresh); got.Code != 200 || !strings.Contains(got.Body.String(), "Test student") {
		t.Fatal("student dashboard missing")
	}
	if got := request(a, "GET", "/admin", nil, fresh); got.Code != 403 {
		t.Fatal("student accessed admin")
	}
	if got := request(a, "GET", "/student", nil, c); got.Header().Get("Location") != "/login" {
		t.Fatal("old session remained")
	}
	reloaded, err := newApp(file)
	if err != nil {
		t.Fatal(err)
	}
	saved := reloaded.users[u.Email]
	if saved.MustChange || !matches(saved, "NewPass8") || matches(saved, "temporary-pass-123") {
		t.Fatal("password persistence failed")
	}
	for _, path := range []string{"/data/accounts.json", "/.git/config", "/main.go", "/templates/portal.html", "/tahsin/academic-calendar.html"} {
		if got := request(a, "GET", path, nil, nil); got.Code != 404 {
			t.Fatalf("private path exposed: %s", path)
		}
	}
}
func TestAdminCreationResetAndOrigins(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["admin-session"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "admin-session"}
	form := url.Values{"csrf": {"csrf"}, "action": {"create"}, "email": {"pupil@example.com"}, "name": {"Pupil"}, "student_id": {"1001"}, "class": {"1"}}
	w := request(a, "POST", "/admin", form, c)
	if w.Code != 303 || w.Header().Get("Location") != "/admin" {
		t.Fatalf("expected 303 redirect to /admin, got %d", w.Code)
	}
	page1 := request(a, "GET", "/admin", nil, c)
	if !strings.Contains(page1.Body.String(), "Temporary password:") || !strings.Contains(page1.Body.String(), "copyPasswordBtn") {
		t.Fatal("expected temporary password banner with copy button on first GET")
	}
	pageRefresh := request(a, "GET", "/admin", nil, c)
	if strings.Contains(pageRefresh.Body.String(), "Temporary password:") {
		t.Fatal("temporary password was shown again after refresh")
	}
	// The email typed in the form is ignored: the login email comes from the ID.
	if _, typed := a.users["pupil@example.com"]; typed {
		t.Fatal("typed email should not be used for a new student")
	}
	genEmail := fmt.Sprintf("%d01001@smpilot.edu.bd", time.Now().Year())
	u, ok := a.users[genEmail]
	if !ok || !u.MustChange || u.Role != "student" {
		t.Fatal("account creation failed")
	}
	if want := fmt.Sprintf("%d-01-001", time.Now().Year()); u.StudentID != want {
		t.Fatalf("expected generated student ID %s, got %q", want, u.StudentID)
	}
	form.Set("email", genEmail)
	oldHash := u.Hash
	a.sessions["pupil-session"] = Session{u.Email, "pupil-csrf", time.Now().Add(time.Hour)}
	form.Set("action", "reset")
	request(a, "POST", "/admin", form, c)
	if a.users[u.Email].Hash == oldHash {
		t.Fatal("reset did not change password")
	}
	if _, ok := a.sessions["pupil-session"]; ok {
		t.Fatal("reset did not revoke sessions")
	}
	r := httptest.NewRequest("POST", "http://school.test/admin", strings.NewReader(form.Encode()))
	r.Header.Set("Origin", "http://attacker.test")
	r.AddCookie(c)
	w = httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("cross-origin post accepted")
	}
	a.attempts["192.0.2.1"] = Attempts{10, time.Now().Add(time.Minute)}
	w = request(a, "POST", "/login", url.Values{"email": {"bad@example.com"}, "password": {"wrong"}}, nil)
	if w.Code != 429 {
		t.Fatal("login rate limit missing")
	}
}

func TestSuperAdminPermissionsAndStudentRefusal(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	// 1. Setup student, school admin, and superadmin
	a.users["student@smpilot.edu.bd"] = User{Email: "student@smpilot.edu.bd", Role: "student"}
	a.sessions["student-sess"] = Session{"student@smpilot.edu.bd", "stu-csrf", time.Now().Add(time.Hour)}
	stuCookie := &http.Cookie{Name: "school_session", Value: "student-sess"}

	a.users["admin@smpilot.edu.bd"] = User{Email: "admin@smpilot.edu.bd", Role: "admin"}
	a.sessions["admin-sess"] = Session{"admin@smpilot.edu.bd", "adm-csrf", time.Now().Add(time.Hour)}
	admCookie := &http.Cookie{Name: "school_session", Value: "admin-sess"}

	a.users["super@smpilot.edu.bd"] = User{Email: "super@smpilot.edu.bd", Role: "superadmin"}
	a.sessions["super-sess"] = Session{"super@smpilot.edu.bd", "sup-csrf", time.Now().Add(time.Hour)}
	supCookie := &http.Cookie{Name: "school_session", Value: "super-sess"}

	// 2. Student trying GET /admin and all POST actions on /admin -> MUST be refused with 403
	if w := request(a, "GET", "/admin", nil, stuCookie); w.Code != 403 {
		t.Fatalf("student GET /admin not refused: %d", w.Code)
	}
	for _, action := range []string{"admin-create", "admin-reset", "admin-delete", "create", "reset", "group", "teacher-add", "teacher-update", "teacher-delete", "notice-add", "notice-delete"} {
		w := request(a, "POST", "/admin", url.Values{
			"csrf":        {"stu-csrf"},
			"action":      {action},
			"admin_email": {"admin@smpilot.edu.bd"},
			"email":       {"student@smpilot.edu.bd"},
		}, stuCookie)
		if w.Code != 403 {
			t.Fatalf("student POST /admin action=%s was not refused: got %d", action, w.Code)
		}
	}

	// 3. Regular School Admin trying Super Admin actions (admin-create, admin-reset, admin-delete) -> MUST be refused with 403
	for _, action := range []string{"admin-create", "admin-reset", "admin-delete"} {
		w := request(a, "POST", "/admin", url.Values{
			"csrf":        {"adm-csrf"},
			"action":      {action},
			"admin_name":  {"Unauthorized Admin"},
			"admin_email": {"hacker@smpilot.edu.bd"},
		}, admCookie)
		if w.Code != 403 {
			t.Fatalf("regular admin POST /admin action=%s was not refused: got %d", action, w.Code)
		}
	}

	// 4. Super Admin performing admin-create, admin-reset, admin-delete -> Succeeds with 303
	w := request(a, "POST", "/admin", url.Values{
		"csrf":        {"sup-csrf"},
		"action":      {"admin-create"},
		"admin_name":  {"New Office Admin"},
		"admin_email": {"newadmin@smpilot.edu.bd"},
	}, supCookie)
	if w.Code != 303 {
		t.Fatalf("superadmin admin-create failed: %d", w.Code)
	}
	if _, exists := a.users["newadmin@smpilot.edu.bd"]; !exists {
		t.Fatal("superadmin failed to create new admin")
	}

	// 5. School Admin can publish and delete notices that appear live on /api/notices
	w = request(a, "POST", "/admin", url.Values{
		"csrf":            {"adm-csrf"},
		"action":          {"notice-add"},
		"notice_title":    {"Sports Day Announcement"},
		"notice_category": {"Event"},
		"notice_date":     {"2026-12-01"},
		"notice_summary":  {"Annual Sports Day will be held on the school ground."},
		"notice_pinned":   {"true"},
	}, admCookie)
	if w.Code != 303 {
		t.Fatalf("admin notice-add failed: %d", w.Code)
	}
	apiRes := request(a, "GET", "/api/notices", nil, nil)
	if apiRes.Code != 200 || !strings.Contains(apiRes.Body.String(), "Sports Day Announcement") {
		t.Fatalf("expected new notice in /api/notices: %s", apiRes.Body.String())
	}
}

func TestSeparateLoginRoles(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"admin", "student"} {
		u := User{Email: role + "@example.com", Role: role}
		setPassword(&u, "password-for-test")
		a.users[u.Email] = u
		correct := "/login"
		wrong := "/admin/login"
		target := "/student"
		if role == "admin" {
			correct, wrong, target = wrong, correct, "/admin"
		}
		form := url.Values{"email": {u.Email}, "password": {"password-for-test"}}
		rejected := request(a, "POST", wrong, form, nil)
		if rejected.Code != 200 || len(rejected.Result().Cookies()) != 0 || !strings.Contains(rejected.Body.String(), "incorrect") {
			t.Fatal("wrong login accepted", role)
		}
		accepted := request(a, "POST", correct, form, nil)
		if accepted.Header().Get("Location") != target {
			t.Fatal("correct login rejected", role)
		}
		cookie := accepted.Result().Cookies()[0]
		page := request(a, "GET", wrong, nil, cookie)
		if page.Code != 200 || page.Header().Get("Location") != "" {
			t.Fatal("wrong-role session redirected to dashboard")
		}
		logout := request(a, "POST", "/logout", url.Values{"csrf": {a.sessions[cookie.Value].CSRF}}, cookie)
		if logout.Header().Get("Location") != correct {
			t.Fatal("wrong logout destination")
		}
	}
	if w := request(a, "GET", "/admin", nil, nil); w.Header().Get("Location") != "/admin/login" {
		t.Fatal("admin login redirect missing")
	}
}

func TestProtectedActionsAndSessionExpiry(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["admin"] = Session{"office@example.com", "secret", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "admin"}
	for _, path := range []string{"/admin", "/change-password", "/logout"} {
		for _, csrf := range []string{"", "wrong"} {
			w := request(a, "POST", path, url.Values{"csrf": {csrf}}, c)
			if w.Code != 403 {
				t.Fatalf("%s accepted invalid CSRF", path)
			}
		}
	}
	if w := request(a, "GET", "/logout", nil, c); w.Code != 405 {
		t.Fatal("GET logged user out")
	}
	if _, ok := a.sessions[c.Value]; !ok {
		t.Fatal("rejected request removed session")
	}
	a.users["pupil@example.com"] = User{Email: "pupil@example.com", Role: "student"}
	a.sessions["pupil"] = Session{"pupil@example.com", "student-token", time.Now().Add(time.Hour)}
	w := request(a, "POST", "/admin", url.Values{"csrf": {"student-token"}, "action": {"reset"}, "email": {"office@example.com"}}, &http.Cookie{Name: "school_session", Value: "pupil"})
	if w.Code != 403 {
		t.Fatal("student could perform admin action")
	}
	a.sessions["admin"] = Session{"office@example.com", "secret", time.Now().Add(-time.Second)}
	if w := request(a, "GET", "/admin", nil, c); w.Header().Get("Location") != "/admin/login" {
		t.Fatal("expired session accepted")
	}
	a.secure = true
	recorder := httptest.NewRecorder()
	a.cookie(recorder, "new-session", 28800)
	cookie := recorder.Result().Cookies()[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("secure cookie flags missing")
	}
}

func TestLoginReplacesExistingSession(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["old-session"] = Session{"office@example.com", "old-token", time.Now().Add(time.Hour)}
	u := User{Email: "pupil@example.com", Role: "student"}
	setPassword(&u, "password123")
	a.users[u.Email] = u
	w := request(a, "POST", "/login", url.Values{"email": {u.Email}, "password": {"password123"}}, &http.Cookie{Name: "school_session", Value: "old-session"})
	if w.Code != 303 {
		t.Fatal("login failed")
	}
	fresh := w.Result().Cookies()[0]
	if fresh.Value == "old-session" || a.sessions[fresh.Value].CSRF == "old-token" {
		t.Fatal("session was not rotated")
	}
	if _, ok := a.sessions["old-session"]; ok {
		t.Fatal("previous session still valid")
	}
	csrf := a.sessions[fresh.Value].CSRF
	request(a, "POST", "/logout", url.Values{"csrf": {csrf}}, fresh)
	if w := request(a, "GET", "/student", nil, fresh); w.Header().Get("Location") != "/login" {
		t.Fatal("logged-out session usable")
	}
}

func TestStudentProfileCannotBeSelectedByURL(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["alice@example.com"] = User{Email: "alice@example.com", Name: "Alice Student", StudentID: "1001", Role: "student", Class: "7"}
	a.users["bob@example.com"] = User{Email: "bob@example.com", Name: "Bob Student", StudentID: "2002", Role: "student", Class: "9"}
	a.sessions["alice-session"] = Session{"alice@example.com", "alice-csrf", time.Now().Add(time.Hour)}
	cookie := &http.Cookie{Name: "school_session", Value: "alice-session"}
	for _, path := range []string{"/student", "/student?id=2002", "/student?student_id=2002&email=bob@example.com"} {
		w := request(a, "GET", path, nil, cookie)
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(body, "Alice Student") || !strings.Contains(body, "1001") {
			t.Fatalf("own profile missing: %s", path)
		}
		if strings.Contains(body, "Bob Student") || strings.Contains(body, "bob@example.com") || strings.Contains(body, "2002") {
			t.Fatalf("another student's profile leaked: %s", path)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("private page can be cached")
		}
		anonymous := request(a, "GET", path, nil, nil)
		if anonymous.Header().Get("Location") != "/login" {
			t.Fatal("anonymous profile access")
		}
	}
	if w := request(a, "GET", "/student/2002", nil, cookie); w.Code != 404 {
		t.Fatal("unexpected ID-based profile route")
	}
}

func TestAttendancePageAccess(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if w := request(a, "GET", "/student/attendance", nil, nil); w.Header().Get("Location") != "/login" {
		t.Fatal("attendance accessible anonymously")
	}
	a.users["pupil@example.com"] = User{Email: "pupil@example.com", Name: "Own Student", Class: "2", Role: "student", MustChange: true}
	a.sessions["pupil"] = Session{"pupil@example.com", "csrf", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "pupil"}
	if w := request(a, "GET", "/student/attendance", nil, c); w.Header().Get("Location") != "/change-password" {
		t.Fatal("password change bypass")
	}
	u := a.users["pupil@example.com"]
	u.MustChange = false
	a.users[u.Email] = u
	w := request(a, "GET", "/student/attendance?id=someone-else", nil, c)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Own Student") || !strings.Contains(w.Body.String(), "sp-att-calendar") {
		t.Fatal("attendance page failed")
	}
	if !strings.Contains(w.Body.String(), "var tab = 'attendance'") {
		t.Fatal("/student/attendance should open the Attendance tab")
	}
}

func TestCloudHostingReadiness(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if w := request(a, "GET", "/healthz", nil, nil); w.Code != http.StatusOK || w.Body.String() != "ok" {
		t.Fatalf("healthz check failed: %d %q", w.Code, w.Body.String())
	}
	r := httptest.NewRequest("POST", "http://school.test/login", strings.NewReader("email=nobody@example.com&password=bad"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("Origin", "https://school.test")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("reverse proxy https POST failed with status %d", w.Code)
	}
	a.ensureDemoAccounts()
	dump, err := os.ReadFile(filepath.Join(filepath.Dir(a.file), "school_dump.sql"))
	if err != nil || !strings.Contains(string(dump), "INSERT INTO users") || !strings.Contains(string(dump), "INSERT INTO teachers") {
		t.Fatalf("expected SQL dump to be generated: %v", err)
	}
}

func TestAdminTabsAndStudentProfile(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["adm"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	c := &http.Cookie{Name: "school_session", Value: "adm"}
	a.users["pupil@example.com"] = User{Email: "pupil@example.com", Name: "Rahim Uddin", StudentID: "1001", Class: "6", Role: "student"}
	a.users["other@example.com"] = User{Email: "other@example.com", Name: "Karim", StudentID: "1002", Class: "7", Role: "student"}
	for _, tab := range []string{"", "students", "teachers", "notices", "admins"} {
		if w := request(a, "GET", "/admin?tab="+tab, nil, c); w.Code != 200 {
			t.Fatalf("tab %q failed: %d", tab, w.Code)
		}
	}
	if w := request(a, "GET", "/admin?tab=admins", nil, c); strings.Contains(w.Body.String(), "Create a School Admin account") {
		t.Fatal("school admin saw super admin section")
	}
	form := url.Values{"csrf": {"csrf"}, "action": {"profile-update"}, "email": {"pupil@example.com"}, "name": {"Rahim Uddin"},
		"father_name": {"Abdul Uddin"}, "mother_name": {"Amina Begum"}, "parent_phone": {"01711-223344"}, "address": {"House 5, Dhaka"}, "date_of_birth": {"2014-03-02"}, "gender": {"Male"}, "blood_group": {"O+"}}
	w := request(a, "POST", "/admin?tab=student&email=pupil@example.com", form, c)
	if w.Code != 303 || !strings.Contains(w.Header().Get("Location"), "tab=student") {
		t.Fatalf("profile save redirect: %d %s", w.Code, w.Header().Get("Location"))
	}
	if a.users["pupil@example.com"].ParentPhone != "01711-223344" || a.users["pupil@example.com"].FatherName != "Abdul Uddin" {
		t.Fatal("profile not saved")
	}
	page := request(a, "GET", "/admin?tab=student&email=pupil@example.com", nil, c)
	if !strings.Contains(page.Body.String(), "Amina Begum") || !strings.Contains(page.Body.String(), "House 5, Dhaka") {
		t.Fatal("profile page missing saved details")
	}
	form.Set("parent_phone", "abc")
	request(a, "POST", "/admin?tab=student&email=pupil@example.com", form, c)
	if a.users["pupil@example.com"].ParentPhone != "01711-223344" {
		t.Fatal("invalid phone accepted")
	}
	// A student must not read or edit profiles.
	a.sessions["stu"] = Session{"other@example.com", "scsrf", time.Now().Add(time.Hour)}
	sc := &http.Cookie{Name: "school_session", Value: "stu"}
	if w := request(a, "GET", "/admin?tab=student&email=pupil@example.com", nil, sc); w.Code != 403 || strings.Contains(w.Body.String(), "Amina") {
		t.Fatal("student could view profile")
	}
	form.Set("csrf", "scsrf")
	form.Set("parent_phone", "01800000000")
	if w := request(a, "POST", "/admin?tab=student", form, sc); w.Code != 403 || a.users["pupil@example.com"].ParentPhone == "01800000000" {
		t.Fatal("student could edit profile")
	}
	// Admin can publish results and record attendance for a student, and the student sees them on /student.
	resForm := url.Values{
		"csrf":    {"csrf"},
		"action":  {"result-save"},
		"email":   {"pupil@example.com"},
		"exam":    {"Annual Examination"},
		"subject": {"Mathematics"},
		"marks":   {"88"},
	}
	if w := request(a, "POST", "/admin?tab=student&email=pupil@example.com", resForm, c); w.Code != 303 {
		t.Fatalf("result-save failed: %d", w.Code)
	}
	if len(a.users["pupil@example.com"].Results) != 1 || a.users["pupil@example.com"].Results[0].Grade != "A+" {
		t.Fatalf("expected 1 A+ result, got %+v", a.users["pupil@example.com"].Results)
	}
	attForm := url.Values{
		"csrf":    {"csrf"},
		"action":  {"attendance-save"},
		"email":   {"pupil@example.com"},
		"date":    {"2026-11-10"},
		"subject": {"Mathematics"},
		"status":  {"present"},
	}
	if w := request(a, "POST", "/admin?tab=student&email=pupil@example.com", attForm, c); w.Code != 303 {
		t.Fatalf("attendance-save failed: %d", w.Code)
	}
	if len(a.users["pupil@example.com"].Attendance) != 1 {
		t.Fatalf("expected 1 attendance record, got %d", len(a.users["pupil@example.com"].Attendance))
	}
	a.sessions["pupil-sess"] = Session{"pupil@example.com", "pcsrf", time.Now().Add(time.Hour)}
	pc := &http.Cookie{Name: "school_session", Value: "pupil-sess"}
	stuDash := request(a, "GET", "/student", nil, pc)
	if stuDash.Code != 200 || !strings.Contains(stuDash.Body.String(), "Annual Examination") || !strings.Contains(stuDash.Body.String(), "Amina Begum") {
		t.Fatal("student dashboard did not show published result or guardian details")
	}
}

// The Super Admin must come only from environment variables, never from the code.
func TestSuperAdminComesFromEnvironment(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SUPERADMIN_EMAIL", "")
	t.Setenv("SUPERADMIN_PASSWORD", "")
	a.ensureSuperAdmin()
	if len(a.users) != 0 {
		t.Fatal("super admin created without environment variables")
	}
	t.Setenv("SUPERADMIN_EMAIL", "Owner@Example.com")
	t.Setenv("SUPERADMIN_PASSWORD", "short")
	a.ensureSuperAdmin()
	if len(a.users) != 0 {
		t.Fatal("weak password accepted")
	}
	t.Setenv("SUPERADMIN_PASSWORD", "a-long-secret-1")
	a.ensureSuperAdmin()
	u, ok := a.users["owner@example.com"]
	if !ok || u.Role != "superadmin" || !matches(u, "a-long-secret-1") {
		t.Fatal("super admin was not created from environment variables")
	}
}

func TestThreeTierRolePermissions(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.users["pupil@example.com"] = User{Email: "pupil@example.com", Name: "Rahim", StudentID: "901", Class: "9", Group: "Science", Role: "student"}
	a.users["math@example.com"] = User{Email: "math@example.com", Name: "Math Teacher", Role: "teacher", TeacherSubject: "Mathematics", TeacherClasses: []string{"9"}}
	a.users["office@example.com"] = User{Email: "office@example.com", Name: "Office Admin", Role: "admin"}
	a.users["boss@example.com"] = User{Email: "boss@example.com", Name: "Super Admin", Role: "superadmin"}

	a.sessions["t-sess"] = Session{"math@example.com", "tcsrf", time.Now().Add(time.Hour)}
	a.sessions["a-sess"] = Session{"office@example.com", "acsrf", time.Now().Add(time.Hour)}
	a.sessions["s-sess"] = Session{"boss@example.com", "scsrf", time.Now().Add(time.Hour)}

	tc := &http.Cookie{Name: "school_session", Value: "t-sess"}
	ac := &http.Cookie{Name: "school_session", Value: "a-sess"}
	sc := &http.Cookie{Name: "school_session", Value: "s-sess"}

	// Teacher can mark attendance and publish marks for their assigned subject, but cannot perform admin actions.
	attForm := url.Values{
		"csrf":                  {"tcsrf"},
		"action":                {"class-attendance-save"},
		"roll_class":            {"9"},
		"roll_subject":          {"General Mathematics"},
		"roll_date":             {"2026-11-11"},
		"status_pupil@example.com": {"absent"},
	}
	if w := request(a, "POST", "/admin?tab=attendance", attForm, tc); w.Code != 303 {
		t.Fatalf("teacher attendance save failed: %d", w.Code)
	}
	if len(a.users["pupil@example.com"].Attendance) != 1 || a.users["pupil@example.com"].Attendance[0].Status != "absent" {
		t.Fatalf("expected absent record, got %+v", a.users["pupil@example.com"].Attendance)
	}
	// Teachers can NEVER publish marks: the old endpoint is refused and nothing is saved.
	marksForm := url.Values{
		"csrf":                    {"tcsrf"},
		"action":                  {"teacher-marks-save"},
		"roll_class":              {"9"},
		"roll_subject":            {"General Mathematics"},
		"roll_exam":               {"Annual Examination"},
		"marks_pupil@example.com": {"92"},
	}
	if w := request(a, "POST", "/admin?tab=marks", marksForm, tc); w.Code != 403 {
		t.Fatalf("expected 403 when teacher publishes marks, got %d", w.Code)
	}
	if len(a.users["pupil@example.com"].Results) != 0 {
		t.Fatalf("teacher must not save marks, got %+v", a.users["pupil@example.com"].Results)
	}
	// The school admin is the one who publishes marks.
	adminMarks := url.Values{"csrf": {"acsrf"}, "action": {"result-save"}, "email": {"pupil@example.com"}, "exam": {"Annual Examination"}, "subject": {"General Mathematics"}, "marks": {"92"}}
	if w := request(a, "POST", "/admin?tab=student&email=pupil@example.com", adminMarks, ac); w.Code != 303 {
		t.Fatalf("admin marks save failed: %d", w.Code)
	}
	if len(a.users["pupil@example.com"].Results) != 1 || a.users["pupil@example.com"].Results[0].Marks != 92 {
		t.Fatalf("expected 92 marks, got %+v", a.users["pupil@example.com"].Results)
	}
	// Teacher cannot post notices or stats.
	if w := request(a, "POST", "/admin?tab=notices", url.Values{"csrf": {"tcsrf"}, "action": {"notice-add"}}, tc); w.Code != 403 {
		t.Fatalf("expected 403 when teacher posts notice, got %d", w.Code)
	}
	// School Admin cannot take attendance or create/delete other School Admins,
	// but CAN update home page stats, teachers, achievements, gallery, students, etc.
	attForm.Set("csrf", "acsrf")
	if w := request(a, "POST", "/admin?tab=attendance", attForm, ac); w.Code != 403 {
		t.Fatalf("expected 403 when admin takes attendance, got %d", w.Code)
	}
	statsForm := url.Values{"csrf": {"acsrf"}, "action": {"stats-update"}, "total_students": {"900"}, "total_teachers": {"30"}, "total_staff": {"12"}}
	if w := request(a, "POST", "/admin", statsForm, ac); w.Code != 303 || a.stats.TotalStudents != 900 {
		t.Fatalf("school admin stats update failed: %d", w.Code)
	}
	adminCreateForm := url.Values{"csrf": {"acsrf"}, "action": {"admin-create"}, "admin_name": {"Second Admin"}, "admin_email": {"second@example.com"}}
	if w := request(a, "POST", "/admin?tab=admins", adminCreateForm, ac); w.Code != 403 {
		t.Fatalf("expected 403 when school admin creates another admin, got %d", w.Code)
	}
	// Super Admin can create and delete School Admins.
	adminCreateForm.Set("csrf", "scsrf")
	if w := request(a, "POST", "/admin?tab=admins", adminCreateForm, sc); w.Code != 303 {
		t.Fatalf("super admin creating school admin failed: %d", w.Code)
	}
}
