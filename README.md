# School Management System

A school website for S. M. Pilot Model School, with a student and admin portal.
Built as a two-person course project.

## Project structure
```
frontend/    Website pages, styles, scripts, images and downloads
  css/       style.css, language.css, admission.css, about.css, notice.css, achievements.css, contact.css, teachers.css, portal.css, portal-admin.css, portal-student.css
  js/        script.js, language.js, admission.js, teachers.js, portal.js, student-login.js
  images/    Logo, gallery photos, achievement photos and teacher portraits
  downloads/ Admission policy, prospectus and application form
database/    SQL schema files (core_schema.sql, notices_contacts_schema.sql)
templates/   Go HTML templates for Student, Admin and Super Admin portal
```

## Run the website and portal
```bash
go run .
```
Then open http://localhost:8080/home.html

## Team and branches
| Branch | Account | Work |
|---|---|---|
| `Tusher` | AhmedTusher | Home, gallery, teachers, admission pages, Go portal & core SQL |
| `Tahsin` | tahsin-rahman2004 | About, notice, achievements, contact pages & notices/contacts SQL |

Work is merged into `main` through Pull Requests.
