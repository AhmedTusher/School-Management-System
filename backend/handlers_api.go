// handlers_api.go - public JSON API endpoints used by the frontend pages:
//   - GET  /healthz               -> server health check
//   - GET  /api/teachers          -> live faculty list for teachers.html
//   - GET  /api/notices           -> live notice board list for notice.html
//   - GET  /api/gallery           -> live photo list for gallery.html
//   - GET  /api/achievements      -> live achievements list for achievements.html
//   - GET  /api/admissions/seats  -> open seat counts for admission.html & admission-form.html
//   - GET  /api/stats             -> "School at a glance" numbers for home.html
//   - POST /api/admissions        -> online admission form submission (with photo & PDF uploads)
package main

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// servePublicAPI answers public JSON endpoints that do not require a login session.
// It returns true if the request path matched a public API route.
func (a *App) servePublicAPI(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "/healthz" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
		return true
	}
	if r.URL.Path == "/api/alumni" {
		w.Header().Set("Cache-Control", "no-store")
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_ = json.NewEncoder(w).Encode(a.publicAlumni())
		case http.MethodPost:
			var rec AlumniRegistration
			photo := ""
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
				if err := r.ParseMultipartForm(6 << 20); err != nil {
					http.Error(w, "Could not read the registration form. Please choose a JPEG, PNG or WebP photo under 5 MB and try again.", http.StatusBadRequest)
					return true
				}
				batchYear, yearErr := strconv.Atoi(strings.TrimSpace(r.FormValue("batchYear")))
				if yearErr != nil {
					http.Error(w, "Enter a valid batch year.", http.StatusBadRequest)
					return true
				}
				rec = AlumniRegistration{Name: r.FormValue("name"), Email: r.FormValue("email"), CurrentAddress: r.FormValue("currentAddress"), University: r.FormValue("university"), BatchYear: batchYear, Foreign: r.FormValue("foreign"), CurrentlyWorkingIn: r.FormValue("currentlyWorkingIn")}
				var err error
				photo, err = a.saveUploadedImage(r, "photo", "images/alumni", "al-")
				if err != nil {
					http.Error(w, "A valid profile photo is required (JPEG, PNG or WebP, up to 5 MB).", http.StatusBadRequest)
					return true
				}
			} else {
				r.Body = http.MaxBytesReader(w, r.Body, 16384)
				if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
					http.Error(w, "Invalid alumni registration data", http.StatusBadRequest)
					return true
				}
			}
			if err := a.registerAlumnus(rec, photo); err != nil {
				a.removeAlumniPhoto(photo)
				if err == errDuplicateAlumniEmail {
					http.Error(w, "A registration with this email already exists.", http.StatusConflict)
				} else {
					http.Error(w, err.Error(), http.StatusBadRequest)
				}
				return true
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "Your registration was received and is pending approval."})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return true
	}
	// Public list of teachers (JSON). teachers.js reads it so the page updates live.
	if r.URL.Path == "/api/office-staff" {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		items := append([]OfficeStaff{}, a.officeStaff...)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(items)
		return true
	}
	// Public list of teachers (JSON). teachers.js reads it so the page updates live.
	if r.URL.Path == "/api/teachers" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		teachers := append([]Teacher(nil), a.teachers...)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(teachers)
		return true
	}
	// Public list of notices (JSON). notice.html reads it so new notices appear live.
	if r.URL.Path == "/api/notices" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		notices := append([]NoticeRecord(nil), a.notices...)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(notices)
		return true
	}
	// Public list of gallery photos (JSON). gallery.html reads it live.
	if r.URL.Path == "/api/gallery" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		items := append([]GalleryItem(nil), a.gallery...)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(items)
		return true
	}
	// Public list of achievements (JSON). achievements.html reads it live.
	if r.URL.Path == "/api/achievements" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		items := append([]AchievementRecord(nil), a.achievements...)
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(items)
		return true
	}
	// Public seat availability for admission.html and admission-form.html.
	if r.URL.Path == "/api/admissions/seats" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		seats := a.seats
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(seats)
		return true
	}
	// Public "School at a glance" statistics for home.html.
	if r.URL.Path == "/api/stats" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		a.mu.Lock()
		st := a.stats
		st.TotalStudents = 0
		for _, user := range a.users {
			if user.Role == "student" {
				st.TotalStudents++
			}
		}
		st.TotalTeachers = len(a.teachers)
		st.TotalStaff = len(a.officeStaff)
		st.Established = 1948
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(st)
		return true
	}
	// Public endpoint where admission-form.html submits an online application to the school office.
	if r.URL.Path == "/api/admissions" {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		// Spam protection: at most 3 applications per hour from one address. Checked
		// before the upload is read, because uploaded files are saved to disk.
		if a.overLimit(a.admissionHits, r, 3) {
			http.Error(w, "Too many applications. Please try again later or apply at the school office.", http.StatusTooManyRequests)
			return true
		}
		var app AdmissionApplication
		var uploadedFiles []string
		removeUploadedFiles := func() {
			for _, file := range uploadedFiles {
				_ = os.Remove(filepath.Join(a.frontendDir, filepath.FromSlash(file)))
			}
		}
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
			if err := r.ParseMultipartForm(16 << 20); err != nil {
				http.Error(w, "Invalid form or uploaded files exceed limit", 400)
				return true
			}
			app.StudentName = strings.TrimSpace(r.FormValue("student"))
			app.StudentBangla = strings.TrimSpace(r.FormValue("studentBangla"))
			app.Class = strings.TrimSpace(r.FormValue("class"))
			app.Group = strings.TrimSpace(r.FormValue("group"))
			app.DOB = strings.TrimSpace(r.FormValue("dob"))
			app.BirthRegistration = strings.TrimSpace(r.FormValue("birthRegistration"))
			app.Gender = strings.TrimSpace(r.FormValue("gender"))
			app.FatherName = strings.TrimSpace(r.FormValue("father"))
			app.MotherName = strings.TrimSpace(r.FormValue("mother"))
			app.GuardianName = strings.TrimSpace(r.FormValue("guardian"))
			app.Relationship = strings.TrimSpace(r.FormValue("relationship"))
			app.GuardianPhone = strings.TrimSpace(r.FormValue("phone"))
			app.GuardianEmail = strings.TrimSpace(r.FormValue("email"))
			app.GuardianNID = strings.TrimSpace(r.FormValue("guardianNid"))
			app.Address = strings.TrimSpace(r.FormValue("address"))
			app.PermanentAddress = strings.TrimSpace(r.FormValue("permanentAddress"))
			app.District = strings.TrimSpace(r.FormValue("district"))
			app.Upazila = strings.TrimSpace(r.FormValue("upazila"))
			app.PreviousSchool = strings.TrimSpace(r.FormValue("previousSchool"))
			app.PreviousResult = strings.TrimSpace(r.FormValue("previousResult"))
			app.PreviousRoll = strings.TrimSpace(r.FormValue("previousRoll"))
			app.Category = strings.TrimSpace(r.FormValue("category"))
			app.CategoryEvidence = strings.TrimSpace(r.FormValue("categoryEvidence"))
			var uploadErr error
			app.StudentPhoto, uploadErr = a.saveUploadedAdmissionFile(r, "studentPhoto")
			if uploadErr == nil {
				uploadedFiles = append(uploadedFiles, app.StudentPhoto)
			}
			if uploadErr == nil && app.Class != "1" {
				app.TransferCertificate, uploadErr = a.saveUploadedAdmissionFile(r, "transferCertificate")
				if uploadErr == nil {
					uploadedFiles = append(uploadedFiles, app.TransferCertificate)
				}
			}
			if uploadErr == nil && app.Class != "1" {
				app.AcademicCertificate, uploadErr = a.saveUploadedAdmissionFile(r, "academicCertificate")
				if uploadErr == nil {
					uploadedFiles = append(uploadedFiles, app.AcademicCertificate)
				}
			}
			if uploadErr != nil {
				removeUploadedFiles()
				http.Error(w, "Required admission files are missing, invalid, or larger than 5 MB.", http.StatusBadRequest)
				return true
			}
		} else {
			r.Body = http.MaxBytesReader(w, r.Body, 32768)
			if err := json.NewDecoder(r.Body).Decode(&app); err != nil {
				http.Error(w, "Invalid application data", 400)
				return true
			}
			app.StudentName = strings.TrimSpace(app.StudentName)
			app.Class = strings.TrimSpace(app.Class)
			app.GuardianName = strings.TrimSpace(app.GuardianName)
			app.GuardianPhone = strings.TrimSpace(app.GuardianPhone)
			if !strings.HasPrefix(app.StudentPhoto, "downloads/") && !strings.HasPrefix(app.StudentPhoto, "images/") {
				app.StudentPhoto = ""
			}
			if !strings.HasPrefix(app.TransferCertificate, "downloads/") {
				app.TransferCertificate = ""
			}
			if !strings.HasPrefix(app.AcademicCertificate, "downloads/") {
				app.AcademicCertificate = ""
			}
		}
		if app.StudentName == "" || len(app.StudentName) > 120 || app.Class == "" || strings.TrimSpace(app.GuardianPhone) == "" {
			removeUploadedFiles()
			http.Error(w, "Missing required applicant fields", 400)
			return true
		}
		if app.Class != "6" && app.Class != "7" && app.Class != "8" && app.Class != "9" {
			http.Error(w, "Online admission is only available for Classes 6–9.", 400)
			return true
		}
		a.mu.Lock()
		app.ID = "APP-" + strings.ToUpper(token()[:8])
		app.Status = "Pending"
		app.SubmittedAt = time.Now().Format("2006-01-02 15:04")
		previousAdmissions := a.admissions
		a.admissions = append([]AdmissionApplication{app}, previousAdmissions...)
		saveErr := a.saveAdmissions()
		if saveErr != nil {
			a.admissions = previousAdmissions
		}
		a.mu.Unlock()
		if saveErr != nil {
			removeUploadedFiles()
			http.Error(w, "Unable to save the application. Please try again later.", http.StatusInternalServerError)
			return true
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": app.ID, "status": app.Status})
		return true
	}
	// Public contact enquiry submission endpoint for contact.html.
	if r.URL.Path == "/api/contacts" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return true
		}
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		// Spam protection: at most 5 messages per hour from one address.
		if a.overLimit(a.contactHits, r, 5) {
			http.Error(w, "Too many messages. Please try again later or call the school office.", http.StatusTooManyRequests)
			return true
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		var input struct {
			Name    string `json:"name"`
			Phone   string `json:"phone"`
			Email   string `json:"email"`
			Subject string `json:"subject"`
			Message string `json:"message"`
		}
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				http.Error(w, "Invalid contact message payload", http.StatusBadRequest)
				return true
			}
		} else {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Invalid contact form data", http.StatusBadRequest)
				return true
			}
			input.Name = r.FormValue("name")
			input.Phone = r.FormValue("phone")
			input.Email = r.FormValue("email")
			input.Subject = r.FormValue("subject")
			input.Message = r.FormValue("message")
		}
		name := strings.TrimSpace(input.Name)
		phone := strings.TrimSpace(input.Phone)
		email := strings.ToLower(strings.TrimSpace(input.Email))
		subject := strings.TrimSpace(input.Subject)
		body := strings.TrimSpace(input.Message)
		if name == "" || len(name) > 100 || phone == "" || len(phone) > 30 || len(email) > 254 || subject == "" || len(subject) > 140 || body == "" || len(body) > 1500 {
			http.Error(w, "Enter a valid name, phone, subject, and message.", http.StatusBadRequest)
			return true
		}
		rec := ContactEnquiry{
			ID:          "MSG-" + strings.ToUpper(token()[:6]),
			SenderName:  name,
			SenderPhone: phone,
			SenderEmail: email,
			Subject:     subject,
			Message:     body,
			Status:      "Unread",
			SubmittedAt: time.Now().Format("2006-01-02 15:04"),
		}
		a.mu.Lock()
		previousContacts := a.contacts
		a.contacts = append([]ContactEnquiry{rec}, previousContacts...)
		saveErr := a.saveContacts()
		if saveErr != nil {
			a.contacts = previousContacts
		}
		a.mu.Unlock()
		if saveErr != nil {
			http.Error(w, "Unable to save your message. Please try again later.", http.StatusInternalServerError)
			return true
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": rec.ID})
		return true
	}
	return false
}

// overLimit reports whether this address has already sent max requests in the
// last hour; if not, it counts this one. Local testing (127.0.0.1, ::1) is never
// limited. The caller must not hold a.mu.
func (a *App) overLimit(hits map[string][]time.Time, r *http.Request, max int) bool {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || ip == "127.0.0.1" || ip == "::1" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cutoff := time.Now().Add(-time.Hour)
	recent := hits[ip][:0]
	for _, ts := range hits[ip] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) >= max {
		hits[ip] = recent
		return true
	}
	hits[ip] = append(recent, time.Now())
	return false
}
