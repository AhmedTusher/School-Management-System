package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func alumniJSONRequest(a *App, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://school.test"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}

func TestAlumniRegistrationDuplicateApprovalRejectionAndPrivacy(t *testing.T) {
	dataFile := filepath.Join(t.TempDir(), "accounts.json")
	a, err := newApp(dataFile)
	if err != nil {
		t.Fatal(err)
	}

	payload := "{\"name\":\"Amina Rahman\",\"email\":\"amina@example.com\",\"currentAddress\":\"Dhaka\",\"university\":\"Dhaka University\",\"foreign\":\"No\",\"currentlyWorkingIn\":\"Research\"}"
	registered := alumniJSONRequest(a, http.MethodPost, "/api/alumni", payload)
	if registered.Code != http.StatusCreated {
		t.Fatalf("registration failed: %d %s", registered.Code, registered.Body.String())
	}
	if len(a.alumni) != 1 || a.alumni[0].Status != alumniPending {
		t.Fatalf("registration should be stored as pending: %#v", a.alumni)
	}
	reloaded, err := newApp(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.alumni) != 1 || reloaded.alumni[0].Email != "amina@example.com" || reloaded.alumni[0].Status != alumniPending {
		t.Fatalf("registration did not persist after restart: %#v", reloaded.alumni)
	}

	duplicate := alumniJSONRequest(a, http.MethodPost, "/api/alumni", strings.Replace(payload, "amina@example.com", "AMINA@example.com", 1))
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate email status = %d, want %d", duplicate.Code, http.StatusConflict)
	}

	public := alumniJSONRequest(a, http.MethodGet, "/api/alumni", "")
	if public.Code != http.StatusOK || strings.Contains(public.Body.String(), "amina@example.com") || strings.Contains(public.Body.String(), "Amina Rahman") {
		t.Fatalf("pending registration leaked to public directory: %s", public.Body.String())
	}

	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["office-session"] = Session{"office@example.com", "csrf-token", time.Now().Add(time.Hour)}
	cookie := &http.Cookie{Name: "school_session", Value: "office-session"}
	adminPage := request(a, http.MethodGet, "/admin?tab=alumni", nil, cookie)
	if adminPage.Code != http.StatusOK || !strings.Contains(adminPage.Body.String(), "Amina Rahman") || !strings.Contains(adminPage.Body.String(), "amina@example.com") {
		t.Fatalf("admin alumni review page missing registration: %d", adminPage.Code)
	}
	form := url.Values{"csrf": {"csrf-token"}, "action": {"alumni-status"}, "alumni_id": {a.alumni[0].ID}, "status": {alumniApproved}}
	approved := request(a, http.MethodPost, "/admin?tab=alumni", form, cookie)
	if approved.Code != http.StatusSeeOther || a.alumni[0].Status != alumniApproved {
		t.Fatalf("approval failed: status=%d registration=%#v", approved.Code, a.alumni[0])
	}
	public = alumniJSONRequest(a, http.MethodGet, "/api/alumni", "")
	var publicRows []PublicAlumnus
	if err := json.Unmarshal(public.Body.Bytes(), &publicRows); err != nil {
		t.Fatal(err)
	}
	if len(publicRows) != 1 || publicRows[0].Name != "Amina Rahman" || strings.Contains(public.Body.String(), "email") {
		t.Fatalf("approved alumni were missing or private email was exposed: %s", public.Body.String())
	}

	a.alumni = append(a.alumni, AlumniRegistration{ID: "ALM-REJECT", Name: "Rejected Alumnus", Email: "rejected@example.com", CurrentAddress: "Brahmanbaria", University: "National University", Status: alumniPending})
	form.Set("alumni_id", "ALM-REJECT")
	form.Set("status", alumniRejected)
	rejected := request(a, http.MethodPost, "/admin?tab=alumni", form, cookie)
	if rejected.Code != http.StatusSeeOther || a.alumni[1].Status != alumniRejected {
		t.Fatalf("rejection failed: status=%d registration=%#v", rejected.Code, a.alumni[1])
	}
	public = alumniJSONRequest(a, http.MethodGet, "/api/alumni", "")
	if strings.Contains(public.Body.String(), "Rejected Alumnus") || strings.Contains(public.Body.String(), "rejected@example.com") {
		t.Fatalf("rejected registration leaked to public directory: %s", public.Body.String())
	}
}

func TestAlumniRegistrationValidatesRequiredFieldsAndEmail(t *testing.T) {
	dataFile := filepath.Join(t.TempDir(), "accounts.json")
	a, err := newApp(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		`{"email":"valid@example.com","currentAddress":"Dhaka","university":"DU"}`,
		`{"name":"Test","email":"bad-email","currentAddress":"Dhaka","university":"DU"}`,
		`{"name":"Test","email":"valid@example.com","university":"DU"}`,
		`{"name":"Test","email":"valid@example.com","currentAddress":"Dhaka"}`,
		`{"name":"Test","email":"valid@example.com","currentAddress":"Dhaka","university":"DU","foreign":"Maybe"}`,
	}
	for _, payload := range cases {
		if got := alumniJSONRequest(a, http.MethodPost, "/api/alumni", payload); got.Code != http.StatusBadRequest {
			t.Errorf("invalid registration status = %d, want %d: %s", got.Code, http.StatusBadRequest, payload)
		}
	}
	if len(a.alumni) != 0 {
		t.Fatalf("invalid registrations were saved: %#v", a.alumni)
	}
}

func TestAlumniAdminAccessIsRestricted(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.alumni = []AlumniRegistration{{ID: "ALM-1", Name: "Private Alumnus", Email: "private@example.com", Status: alumniPending}}
	a.users["teacher@example.com"] = User{Email: "teacher@example.com", Role: "teacher"}
	a.sessions["teacher-session"] = Session{"teacher@example.com", "teacher-csrf", time.Now().Add(time.Hour)}
	teacherCookie := &http.Cookie{Name: "school_session", Value: "teacher-session"}

	page := request(a, http.MethodGet, "/admin?tab=alumni", nil, teacherCookie)
	if page.Code != http.StatusOK || strings.Contains(page.Body.String(), "Private Alumnus") || strings.Contains(page.Body.String(), "Alumni Management") {
		t.Fatalf("teacher accessed alumni management: status=%d", page.Code)
	}
	form := url.Values{"csrf": {"teacher-csrf"}, "action": {"alumni-status"}, "alumni_id": {"ALM-1"}, "status": {alumniApproved}}
	post := request(a, http.MethodPost, "/admin?tab=alumni", form, teacherCookie)
	if post.Code != http.StatusForbidden || a.alumni[0].Status != alumniPending {
		t.Fatalf("unauthorized alumni approval was not rejected: status=%d", post.Code)
	}
	deleteForm := url.Values{"csrf": {"teacher-csrf"}, "action": {"alumni-delete"}, "alumni_id": {"ALM-1"}}
	deletePost := request(a, http.MethodPost, "/admin?tab=alumni", deleteForm, teacherCookie)
	if deletePost.Code != http.StatusForbidden || len(a.alumni) != 1 {
		t.Fatalf("unauthorized alumni deletion was not rejected: status=%d rows=%d", deletePost.Code, len(a.alumni))
	}

	a.users["student@example.com"] = User{Email: "student@example.com", Role: "student"}
	a.sessions["student-session"] = Session{"student@example.com", "student-csrf", time.Now().Add(time.Hour)}
	studentCookie := &http.Cookie{Name: "school_session", Value: "student-session"}
	studentPage := request(a, http.MethodGet, "/admin?tab=alumni", nil, studentCookie)
	if studentPage.Code != http.StatusForbidden {
		t.Fatalf("student admin access status = %d, want %d", studentPage.Code, http.StatusForbidden)
	}
	a.users["owner@example.com"] = User{Email: "owner@example.com", Role: "superadmin"}
	a.sessions["owner-session"] = Session{"owner@example.com", "owner-csrf", time.Now().Add(time.Hour)}
	ownerCookie := &http.Cookie{Name: "school_session", Value: "owner-session"}
	ownerPage := request(a, http.MethodGet, "/admin?tab=alumni", nil, ownerCookie)
	if ownerPage.Code != http.StatusOK || !strings.Contains(ownerPage.Body.String(), "Alumni Management") {
		t.Fatalf("super admin could not access alumni management: status=%d", ownerPage.Code)
	}
}

func TestAdminCanDeleteAlumnusAndRemovePublicListing(t *testing.T) {
	dataFile := filepath.Join(t.TempDir(), "accounts.json")
	a, err := newApp(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	a.alumni = []AlumniRegistration{{ID: "ALM-DELETE", Name: "Delete Me", Email: "delete@example.com", CurrentAddress: "Dhaka", University: "DU", Status: alumniApproved}}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["office-session"] = Session{"office@example.com", "csrf", time.Now().Add(time.Hour)}
	form := url.Values{"csrf": {"csrf"}, "action": {"alumni-delete"}, "alumni_id": {"ALM-DELETE"}}
	response := request(a, http.MethodPost, "/admin?tab=alumni", form, &http.Cookie{Name: "school_session", Value: "office-session"})
	if response.Code != http.StatusSeeOther || len(a.alumni) != 0 {
		t.Fatalf("delete failed: status=%d alumni=%#v", response.Code, a.alumni)
	}
	public := alumniJSONRequest(a, http.MethodGet, "/api/alumni", "")
	if strings.Contains(public.Body.String(), "Delete Me") {
		t.Fatalf("deleted alumnus remained public: %s", public.Body.String())
	}
	reloaded, err := newApp(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.alumni) != 0 {
		t.Fatalf("unexpected alumni in separate store: %#v", reloaded.alumni)
	}
}

func TestAlumniProfilePhotoUploadIsValidatedAndPublicWhenApproved(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.frontendDir = filepath.Join(t.TempDir(), "frontend")
	a.alumni = []AlumniRegistration{{ID: "ALM-PHOTO", Name: "Photo Alumnus", Email: "photo@example.com", CurrentAddress: "Dhaka", University: "Dhaka University", Status: alumniApproved}}
	a.users["office@example.com"] = User{Email: "office@example.com", Role: "admin"}
	a.sessions["office-session"] = Session{"office@example.com", "csrf-token", time.Now().Add(time.Hour)}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("csrf", "csrf-token")
	_ = writer.WriteField("action", "alumni-photo")
	_ = writer.WriteField("alumni_id", "ALM-PHOTO")
	file, err := writer.CreateFormFile("alumni_photo", "profile.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 0})
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "http://school.test/admin?tab=alumni", &body)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	r.Header.Set("Origin", "http://school.test")
	r.AddCookie(&http.Cookie{Name: "school_session", Value: "office-session"})
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != http.StatusSeeOther || validAlumniPhoto(a.alumni[0].Photo) == "" {
		t.Fatalf("valid profile photo upload failed: status=%d path=%q", w.Code, a.alumni[0].Photo)
	}
	public := alumniJSONRequest(a, http.MethodGet, "/api/alumni", "")
	var rows []PublicAlumnus
	if err := json.Unmarshal(public.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Photo != a.alumni[0].Photo || strings.Contains(public.Body.String(), "photo@example.com") {
		t.Fatalf("approved alumni photo or privacy missing in public listing: %s", public.Body.String())
	}
}

func TestAlumniRegistrationIncludesPhotoAndWaitsForApproval(t *testing.T) {
	a, err := newApp(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	a.frontendDir = filepath.Join(t.TempDir(), "frontend")
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range map[string]string{"name": "Nadia Karim", "email": "nadia@example.com", "currentAddress": "Dhaka", "university": "Dhaka University"} {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	photo, err := writer.CreateFormFile("photo", "profile.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = photo.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 0})
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "http://school.test/api/alumni", &body)
	r.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != http.StatusCreated || len(a.alumni) != 1 || a.alumni[0].Status != alumniPending || validAlumniPhoto(a.alumni[0].Photo) == "" {
		t.Fatalf("photo registration failed: status=%d record=%#v body=%s", w.Code, a.alumni, w.Body.String())
	}
	public := alumniJSONRequest(a, http.MethodGet, "/api/alumni", "")
	if strings.Contains(public.Body.String(), "Nadia Karim") {
		t.Fatalf("pending photo registration appeared publicly: %s", public.Body.String())
	}
}
