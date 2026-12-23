package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type OfficeStaff struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Photo string `json:"photo"`
}

func (a *App) officeStaffFile() string {
	return filepath.Join(filepath.Dir(a.file), "office-staff.json")
}

func (a *App) loadOfficeStaff() error {
	data, err := os.ReadFile(a.officeStaffFile())
	if os.IsNotExist(err) {
		a.officeStaff = []OfficeStaff{}
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &a.officeStaff)
}

func (a *App) saveOfficeStaff() error {
	dir := filepath.Dir(a.officeStaffFile())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(a.officeStaff, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "office-staff-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, a.officeStaffFile())
}

func validOfficePhone(phone string) bool {
	phone = strings.TrimSpace(phone)
	if len(phone) < 5 || len(phone) > 25 {
		return false
	}
	for _, r := range phone {
		if (r < '0' || r > '9') && r != '+' && r != '-' && r != ' ' && r != '(' && r != ')' {
			return false
		}
	}
	return true
}
