// Package labbooking - Usama (2023331088), Day 7
// CR panel: CR (ar teacher) ra department er lab book kore
// (Lab 630, Lab 303, Lab 304). same lab er duita booking kokhono overlap korte pare na.
package labbooking

import "time"

type Lab struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Labs: department er je lab gula book kora jay.
var Labs = []Lab{
	{ID: "lab-630", Name: "Lab 630"},
	{ID: "lab-303", Name: "Lab 303"},
	{ID: "lab-304", Name: "Lab 304"},
}

// lab khola thake 08:00 - 18:00 (midnight theke minute hisabe).
const (
	OpenMinute   = 8 * 60
	CloseMinute  = 18 * 60
	MaxMinutes   = 3 * 60 // ekta booking sorbochcho 3 ghonta
	MaxDaysAhead = 30
)

type Booking struct {
	ID           string    `json:"id"`
	LabID        string    `json:"lab_id"`
	Date         string    `json:"date"`  // YYYY-MM-DD
	Start        string    `json:"start"` // HH:MM
	End          string    `json:"end"`   // HH:MM
	Batch        string    `json:"batch"`
	CourseCode   string    `json:"course_code"`
	Purpose      string    `json:"purpose"`
	BookedByID   string    `json:"-"` // browser e kokhono pathai na
	BookedByName string    `json:"booked_by_name"`
	BookedByReg  string    `json:"booked_by_reg"`
	BookedByRole string    `json:"booked_by_role"`
	CreatedAt    time.Time `json:"created_at"`
}

// Caller: verified JWT theke (user_id, role, reg_no) + DB theke nam.
type Caller struct {
	UserID string
	Role   string
	RegNo  string
	Name   string
}

type BookRequest struct {
	LabID      string `json:"lab_id"`
	Date       string `json:"date"`
	Start      string `json:"start"`
	End        string `json:"end"`
	CourseCode string `json:"course_code"`
	Purpose    string `json:"purpose"`
	Batch      string `json:"batch"` // eta shudhu teacher choose kore, CR sob shomoy nijer batch er jonno book kore
}

type Permissions struct {
	CanBook        bool     `json:"can_book"`
	IsCR           bool     `json:"is_cr"`
	AllowedBatches []string `json:"allowed_batches"`
}

type Slot struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type DaySchedule struct {
	Date     string            `json:"date"`
	Labs     []Lab             `json:"labs"`
	Bookings []Booking         `json:"bookings"`
	Free     map[string][]Slot `json:"free"` // lab id -> khali shomoy
}
