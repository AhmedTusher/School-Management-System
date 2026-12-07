// gallery.go - photos added by admins to the public Gallery page.
// Items are stored in data/gallery.json and uploaded image files are saved
// inside images/gallery/. The public gallery.html page reads /api/gallery.
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// One photo card on the Gallery page.
type GalleryItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Image string `json:"image"`
}

func defaultGallery() []GalleryItem {
	return []GalleryItem{
		{ID: "g-default-1", Title: "ইয়ুথ অ্যাওয়ার্ড পোর্টাল বিষয়ক ওয়ার্কশপ -২০২৬", Image: "images/1.jpg"},
		{ID: "g-default-2", Title: "ওয়ার্কশপে অতিথি ও অংশগ্রহণকারীবৃন্দ", Image: "images/2.jpg"},
		{ID: "g-default-3", Title: "স্কাউট ও আইটি শিক্ষকদের অংশগ্রহণ", Image: "images/3.jpg"},
		{ID: "g-default-4", Title: "সাঁতারে সাফল্য — পুরস্কার প্রদান", Image: "images/4.jpg"},
		{ID: "g-default-5", Title: "মঞ্জু ও মারিয়ার সাফল্যে অভিনন্দন", Image: "images/5.jpg"},
		{ID: "g-default-6", Title: "গ্রীষ্মকালীন ক্রীড়া প্রতিযোগিতা — সাঁতার", Image: "images/6.jpg"},
		{ID: "g-default-7", Title: "Celebrating team success", Image: "images/7.jpg"},
		{ID: "g-default-8", Title: "Sports prize presentation", Image: "images/8.jpg"},
		{ID: "g-default-9", Title: "Teams on the school grounds", Image: "images/9.jpg"},
		{ID: "g-default-10", Title: "School awards gathering", Image: "images/10.jpg"},
		{ID: "g-default-11", Title: "Students and teachers together", Image: "images/11.jpg"},
		{ID: "g-default-12", Title: "A moment of celebration", Image: "images/12.jpg"},
		{ID: "g-default-13", Title: "Team trophy presentation", Image: "images/13.jpg"},
		{ID: "g-default-14", Title: "Our school sports team", Image: "images/14.jpg"},
		{ID: "g-default-15", Title: "Teamwork on the field", Image: "images/15.jpg"},
		{ID: "g-default-16", Title: "Recognising achievement", Image: "images/16.jpg"},
		{ID: "g-default-17", Title: "Celebrating sporting success", Image: "images/17.jpg"},
		{ID: "g-default-18", Title: "Our young achievers", Image: "images/18.jpg"},
		{ID: "g-default-19", Title: "Student medal presentation", Image: "images/19.jpg"},
		{ID: "g-default-20", Title: "Student trophy presentation", Image: "images/20.jpg"},
		{ID: "g-default-21", Title: "Together on campus", Image: "images/21.jpg"},
	}
}

func (a *App) galleryFile() string {
	return filepath.Join(filepath.Dir(a.file), "gallery.json")
}

// Reads gallery.json at start-up (seeds the 21 default school photos if gallery.json does not exist yet).
func (a *App) loadGallery() error {
	data, err := os.ReadFile(a.galleryFile())
	if err == nil {
		return json.Unmarshal(data, &a.gallery)
	}
	if os.IsNotExist(err) {
		a.gallery = defaultGallery()
		_ = a.saveGallery()
		return nil
	}
	return err
}

// Saves gallery.json safely (temporary file, then rename).
func (a *App) saveGallery() error {
	dir := filepath.Dir(a.galleryFile())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(a.gallery, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "gallery-*")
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
	return os.Rename(name, a.galleryFile())
}

// Saves an uploaded image (JPEG, PNG or WebP up to 5 MB) into images/gallery/.
func (a *App) saveUploadedGalleryPhoto(r *http.Request, field string) (string, error) {
	return a.saveUploadedImage(r, field, "images/gallery", "g-")
}

// saveUploadedImage stores an uploaded JPEG, PNG or WebP (up to 5 MB) under dir
// with a random name, and returns its site path. The file type is checked from
// the file's content, not its name. A missing field returns http.ErrMissingFile;
// a bad file returns os.ErrInvalid.
func (a *App) saveUploadedImage(r *http.Request, field, dir, prefix string) (string, error) {
	file, _, err := r.FormFile(field)
	if err != nil {
		return "", err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, (5<<20)+1))
	if err != nil || len(raw) == 0 || len(raw) > 5<<20 {
		return "", os.ErrInvalid
	}
	ext := ""
	switch http.DetectContentType(raw) {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		return "", os.ErrInvalid
	}
	rel := filepath.ToSlash(filepath.Join(dir, prefix+token()[:12]+ext))
	dest := filepath.Join(a.frontendDir, rel)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(dest, raw, 0644); err != nil {
		return "", err
	}
	return rel, nil
}

// Saves an uploaded PDF file (up to 5 MB) into downloads/results/.
func (a *App) saveUploadedResultPDF(r *http.Request, field string) (string, error) {
	file, _, err := r.FormFile(field)
	if err != nil {
		return "", err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, (5<<20)+1))
	if err != nil || len(raw) < 5 || len(raw) > 5<<20 || !bytes.HasPrefix(raw, []byte("%PDF-")) {
		return "", os.ErrInvalid
	}
	rel := filepath.ToSlash(filepath.Join("downloads", "results", "res-"+token()[:12]+".pdf"))
	dest := filepath.Join(a.frontendDir, rel)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(dest, raw, 0644); err != nil {
		return "", err
	}
	return rel, nil
}

// Saves an uploaded admission document or photo (PDF, JPEG, PNG or WebP up to 5 MB) into downloads/admissions/.
func (a *App) saveUploadedAdmissionFile(r *http.Request, field string) (string, error) {
	file, _, err := r.FormFile(field)
	if err != nil {
		return "", err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, (5<<20)+1))
	if err != nil || len(raw) < 5 || len(raw) > 5<<20 {
		return "", os.ErrInvalid
	}
	ext := ""
	if bytes.HasPrefix(raw, []byte("%PDF-")) {
		ext = ".pdf"
	} else {
		switch http.DetectContentType(raw) {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/webp":
			ext = ".webp"
		default:
			return "", os.ErrInvalid
		}
	}
	rel := filepath.ToSlash(filepath.Join("downloads", "admissions", "adm-"+token()[:12]+ext))
	dest := filepath.Join(a.frontendDir, rel)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(dest, raw, 0644); err != nil {
		return "", err
	}
	return rel, nil
}
