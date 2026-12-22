package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	alumniPending  = "pending"
	alumniApproved = "approved"
	alumniRejected = "rejected"
)

var errDuplicateAlumniEmail = errors.New("an alumni registration with this email already exists")
var alumniPhotoPattern = regexp.MustCompile(`^images/alumni/al-[0-9a-f]{12}\.(jpg|png|webp)$`)

// AlumniRegistration contains the private registration email as well as the
// fields shown publicly after approval.
type AlumniRegistration struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Email              string `json:"email"`
	CurrentAddress     string `json:"currentAddress"`
	University         string `json:"university"`
	BatchYear          int    `json:"batchYear"`
	Foreign            string `json:"foreign,omitempty"`
	CurrentlyWorkingIn string `json:"currentlyWorkingIn,omitempty"`
	Photo              string `json:"photo,omitempty"`
	Status             string `json:"status"`
	SubmittedAt        string `json:"submittedAt"`
}

// PublicAlumnus intentionally has no email field.
type PublicAlumnus struct {
	Name               string `json:"name"`
	BatchYear          int    `json:"batchYear,omitempty"`
	University         string `json:"university"`
	CurrentAddress     string `json:"currentAddress"`
	Foreign            string `json:"foreign,omitempty"`
	CurrentlyWorkingIn string `json:"currentlyWorkingIn,omitempty"`
	Photo              string `json:"photo,omitempty"`
}

func (a *App) alumniFile() string {
	return filepath.Join(filepath.Dir(a.file), "alumni.json")
}

func (a *App) loadAlumni() error {
	data, err := os.ReadFile(a.alumniFile())
	if os.IsNotExist(err) {
		a.alumni = []AlumniRegistration{}
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &a.alumni); err != nil {
		return err
	}
	for i := range a.alumni {
		a.alumni[i].Photo = validAlumniPhoto(a.alumni[i].Photo)
	}
	return nil
}

func (a *App) saveAlumni() error {
	return writeJSONAtomic(a.alumniFile(), a.alumni)
}

func (a *App) registerAlumnus(rec AlumniRegistration, photo string) error {
	rec.Name = strings.TrimSpace(rec.Name)
	rec.Email = strings.ToLower(strings.TrimSpace(rec.Email))
	rec.CurrentAddress = strings.TrimSpace(rec.CurrentAddress)
	rec.University = strings.TrimSpace(rec.University)
	rec.Foreign = strings.TrimSpace(rec.Foreign)
	rec.CurrentlyWorkingIn = strings.TrimSpace(rec.CurrentlyWorkingIn)
	rec.Photo = validAlumniPhoto(photo)
	if rec.Name == "" {
		return errors.New("Name is required.")
	}
	if len(rec.Name) > 120 {
		return errors.New("Name must be 120 characters or fewer.")
	}
	if rec.Email == "" {
		return errors.New("Email is required.")
	}
	if !validEmail(rec.Email) {
		return errors.New("Enter a valid email address.")
	}
	if rec.CurrentAddress == "" {
		return errors.New("Current address is required.")
	}
	if len(rec.CurrentAddress) > 300 {
		return errors.New("Current address must be 300 characters or fewer.")
	}
	if rec.University == "" {
		return errors.New("University is required.")
	}
	if rec.BatchYear < 1900 || rec.BatchYear > time.Now().Year() {
		return errors.New("Enter a valid batch year.")
	}
	if len(rec.University) > 160 {
		return errors.New("University must be 160 characters or fewer.")
	}
	if len(rec.CurrentlyWorkingIn) > 160 {
		return errors.New("Currently Working In must be 160 characters or fewer.")
	}
	if rec.Foreign != "" && rec.Foreign != "Yes" && rec.Foreign != "No" {
		return errors.New("foreign must be Yes or No")
	}
	rec.ID = "ALM-" + strings.ToUpper(token()[:8])
	rec.Status = alumniPending
	rec.SubmittedAt = nowTimestamp()

	a.mu.Lock()
	defer a.mu.Unlock()
	for _, existing := range a.alumni {
		if strings.EqualFold(existing.Email, rec.Email) {
			return errDuplicateAlumniEmail
		}
	}
	a.alumni = append([]AlumniRegistration{rec}, a.alumni...)
	if err := a.saveAlumni(); err != nil {
		a.alumni = a.alumni[1:]
		return err
	}
	return nil
}

func nowTimestamp() string {
	return time.Now().Format("2006-01-02 15:04")
}

func (a *App) setAlumniStatus(id, status string) error {
	if status != alumniApproved && status != alumniRejected {
		return errors.New("invalid alumni status")
	}
	// Admin actions run under the request-wide App mutex in ServeHTTP.
	for i := range a.alumni {
		if a.alumni[i].ID != id {
			continue
		}
		old := a.alumni[i].Status
		a.alumni[i].Status = status
		if err := a.saveAlumni(); err != nil {
			a.alumni[i].Status = old
			return err
		}
		return nil
	}
	return errors.New("alumni registration not found")
}

// deleteAlumnus removes a registration and its unreferenced uploaded photo.
// Admin actions run under the request-wide App mutex in ServeHTTP.
func (a *App) deleteAlumnus(id string) error {
	for i := range a.alumni {
		if a.alumni[i].ID != id {
			continue
		}
		removed, photo := a.alumni[i], a.alumni[i].Photo
		a.alumni = append(a.alumni[:i], a.alumni[i+1:]...)
		if err := a.saveAlumni(); err != nil {
			a.alumni = append(a.alumni, AlumniRegistration{})
			copy(a.alumni[i+1:], a.alumni[i:])
			a.alumni[i] = removed
			return err
		}
		a.removeAlumniPhoto(photo)
		return nil
	}
	return errors.New("alumni registration not found")
}

func (a *App) publicAlumni() []PublicAlumnus {
	a.mu.Lock()
	defer a.mu.Unlock()
	items := make([]PublicAlumnus, 0)
	for _, rec := range a.alumni {
		if rec.Status != alumniApproved {
			continue
		}
		items = append(items, PublicAlumnus{
			Name: rec.Name, BatchYear: rec.BatchYear, University: rec.University,
			CurrentAddress: rec.CurrentAddress, Foreign: rec.Foreign,
			CurrentlyWorkingIn: rec.CurrentlyWorkingIn,
			Photo:              validAlumniPhoto(rec.Photo),
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].BatchYear == 0 || items[j].BatchYear == 0 {
			return items[i].BatchYear != 0 && items[j].BatchYear == 0
		}
		if items[i].BatchYear != items[j].BatchYear {
			return items[i].BatchYear > items[j].BatchYear
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items
}

func validAlumniPhoto(path string) string {
	if alumniPhotoPattern.MatchString(path) {
		return path
	}
	return ""
}

// removeAlumniPhoto only deletes an app-generated alumni image that no other
// registration still references.
func (a *App) removeAlumniPhoto(path string) {
	if validAlumniPhoto(path) == "" {
		return
	}
	for _, rec := range a.alumni {
		if rec.Photo == path {
			return
		}
	}
	_ = os.Remove(filepath.Join(a.frontendDir, filepath.FromSlash(path)))
}
