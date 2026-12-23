# School Management System — Bancharampur Govt. SM Pilot Model High School

Bilingual (**English / বাংলা**) school website and four-role web portal for **Bancharampur Govt. SM Pilot Model High School** (Bancharampur, Brahmanbaria, Bangladesh), built with a Go standard-library HTTP backend (`net/http`, `html/template`) and vanilla HTML/CSS/JavaScript frontend.

---

## Features

### Public Website (`frontend/`)
- **Home (`home.html`):** Hero showcase, live *"School at a glance"* counters (`/api/stats`), quick announcement banner, slide-out navigation menu, and synced school phone/email/social footer.
- **About (`about.html`):** School heritage, vision/values, and admin-managed UNO (Chairperson), Head Teacher, and extra leadership quote cards (`/api/stats`).
- **Teachers Directory (`teachers.html`):** Live faculty profiles with Head Teacher highlight and instant search by name, subject, role, or qualification (`/api/teachers`).
- **Online Admissions (`admission.html`, `admission-process.html`, `admission-form.html`):**
  - Live class seat vacancies (`/api/admissions/seats`), admin-editable Important Admission Dates, and downloadable/replaceable Policy, Prospectus, and Blank Application Form files.
  - Multi-section online application form with live Class 9 group seat checks, 5 MB photo/PDF uploads, local browser draft backup, and direct office submission (`POST /api/admissions`).
- **Notice Board (`notice.html`):** Live public notices with pinned items, category badges (`Admission`, `Examination`, `Urgent`, `General`), and PDF attachments (`/api/notices`).
- **Achievements (`achievements.html`) & Gallery (`gallery.html`):** Live achievement cards and campus photo gallery (`/api/achievements`, `/api/gallery`).
- **Alumni (`alumni.html`, `alumni-registration.html`):** Public approved-alumni directory and registration with profile photo upload; admin approval, rejection, photo management, and deletion (`/api/alumni`).
- **Contact (`contact.html`):** Admin-editable phone, email, address, visiting hours, and Facebook/Instagram links (`/api/stats`), interactive visitor enquiry form (`POST /api/contacts` with per-IP rate limiting), embedded Google Map, 6 bilingual FAQ accordions, and a multi-column footer.
- **Academics (`academics.html`) & Portal Gateway (`student-login.html`):** Direct entry points for Student and Staff logins (`/login`, `/admin/login`).

### Four-Tier Portal (`/login`, `/admin/login`, `/student`, `/admin`)
- **Super Admin (`superadmin`):** Full office access plus creating, password-resetting, and removing **School Admin** accounts.
- **School Admin (`admin`):**
  - Manage student database, detailed bilingual profiles, profile correction requests, exam marks, and Class Result Sheet / Report Card PDFs.
  - Manage Home statistics, **About Page** UNO/Head Teacher portraits & extra quotes, **Contact Page** details & visitor message replies, Faculty accounts, Notices, Gallery photos, Achievements, Class Routine & Academic Calendar PDFs, and **Admissions** (class seats, milestone dates, policy/form PDFs, and approving/rejecting applications with automatic SMTP guardian email & SMS notification).
- **Teacher (`teacher`):** Subject-scoped **Attendance Roll** marking and **Enter Results** for assigned classes, plus a read-only **Student Progress** analytics dashboard (`GET /api/teacher/students/...` with Chart.js multi-exam performance and class-average trends; progress data is read-only).
- **Student (`student`):** Read-only bilingual profile (`NameBangla`, `RollNo`, `Section`, masked guardian phone & birth registration), profile correction requests, exam results & downloadable Class Result Sheet / Report Card PDFs, Class Routine & Academic Calendar PDFs, and **Subject Attendance** breakdown (`/student/attendance`).

---

## Project Structure

```text
backend/
  main.go                       Server entrypoint, app state initialization, demo/superadmin seeding
  handlers.go                   Core HTTP router (ServeHTTP), login/logout, password reset, student routes
  handlers_api.go               Public JSON REST endpoints (/healthz, /api/*)
  handlers_admin.go             Admin router, role guards, student/result/attendance handlers
  handlers_office.go            Office content handlers (teachers, notices, gallery, admissions, about, contact)
  accounts.go                   Account store, privacy masking helpers, correction request models
  admissions.go                 Seats, admission dates/files, school stats, About quotes, SMTP email helper
  attendance.go                 Attendance roll calculations & helpers
  auth.go                       Salted SHA-256 password hashing & verification
  database.go                   SQLite/Postgres SQL dump & repository helpers
  gallery.go                    Gallery & achievement photo/PDF upload helpers
  notices_db.go                 Notice repository & default notices
  progress.go                   Student academic trend & class average calculations
  subjects.go                   NCTB Class 1-10 & Class 9-10 group subject mapping
  teachers.go                   Teacher records & default faculty list
  main_test.go                  HTTP auth, role boundary, admin tab, and cloud readiness tests
  progress_test.go              Teacher Student Progress & calculation unit tests
  subjects_test.go              Subject mapping unit tests
  go.mod                        Go module definition (module school)
  templates/portal.html         Go HTML template for login, student, teacher, admin, and superadmin views
  sql/
    core_schema.sql             Core SQL schema (users, teachers, attendance)
    notices_contacts_schema.sql Notices, achievements, and contact enquiries SQL schema

frontend/
  home.html, about.html, teachers.html, achievements.html, admission.html,
  alumni.html, alumni-registration.html,
  admission-process.html, admission-form.html, notice.html, gallery.html,
  contact.html, academics.html, student-login.html
  css/                          style.css, school-pages.css, language.css, home.css, about.css,
                                teachers.css, achievements.css, admission.css, notice.css, gallery.css,
                                contact.css, portal.css, portal-admin.css, portal-student.css
  js/                           script.js, language.js, admission.js, teachers.js, portal.js,
                                student-login.js, progress.js, chart.umd.min.js
  images/                       School crest, campus gallery photos, teacher portraits
  downloads/                    Admission policy PDF, printable prospectus, and application form
```

---

## Public & Portal API Routes

| Method & Path | Purpose |
|---|---|
| `GET /healthz` | Health check (`ok`) |
| `GET /api/stats` | Home statistics, About leadership portraits/quotes, Contact details & social links |
| `GET /api/alumni` | Approved alumni directory; omits email addresses |
| `POST /api/alumni` | Submit an alumni registration for administrator review |
| `GET /api/teachers` | Public teacher directory JSON |
| `GET /api/notices` | Public notice board JSON |
| `GET /api/gallery` | Public gallery items JSON |
| `GET /api/achievements` | Public achievements JSON |
| `GET /api/admissions/seats` | Class seat availability, admission milestone dates, and policy/form file paths |
| `POST /api/admissions` | Online admission form submission (multipart with photo & certificate PDFs) |
| `POST /api/contacts` | Contact page visitor enquiry submission (per-IP rate limited) |
| `GET /api/teacher/students/:id/progress` | Authenticated teacher-only Student Progress chart data |

---

## Run & Test

```bash
cd backend
SEED_DEMO=true go run .
```

Then open **http://localhost:8080/home.html**.

Run the Go test suite:
```bash
cd backend
go test -v ./...
```

### Environment Variables

| Variable | Description |
|---|---|
| `PORT` / `ADDR` | Server listening port / address (default `:8080`) |
| `DATA_FILE` | Path to accounts JSON file (default `data/accounts.json`) |
| `SEED_DEMO` | Set to `true` to seed demo accounts when no non-superadmin users exist |
| `SUPERADMIN_EMAIL` / `SUPERADMIN_PASSWORD` / `SUPERADMIN_NAME` | Bootstrap Super Admin account at startup |
| `COOKIE_SECURE` | Set to `true` behind HTTPS reverse proxies |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` | Optional SMTP credentials for guardian admission & contact reply emails (or `data/smtp.json` locally) |

The running server stores accounts and school records in JSON files under `backend/data/` (or beside the path set by `DATA_FILE`). The SQL schemas and repository helpers are not connected to the running server.

### Demo Accounts (when `SEED_DEMO=true`)
- **School Admin:** `admin@smpilot.edu.bd` / `AdminPass123` (`/admin/login`)
- **Teacher:** `teacher@smpilot.edu.bd` / `TeacherPass123` (`/admin/login`)
- **Student:** `student@smpilot.edu.bd` / `StudentPass123` (`/login`)

---

## Team & Branches

| Branch | GitHub Account | Primary Areas in Repo History |
|---|---|---|
| `Tusher` | `AhmedTusher` | Server entrypoint, core & admin routers, Teacher Progress analytics (Chart.js), portal HTML/CSS/JS, home, teachers, gallery, academics, shared styles & integration tests |
| `Tahsin` | `tahsin-rahman2004` | Accounts, auth, subjects & attendance helpers, public REST APIs, office handlers, SQL schemas, online admissions & SMTP email notifications, dynamic about, contact, notice & achievements pages, portal base/admin CSS |

Work is merged into `main` through Pull Requests.
