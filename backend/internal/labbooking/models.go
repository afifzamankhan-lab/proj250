// Package labbooking - Authored by Usama (2023331088) - Day 7
// CR Panel: Class Representatives (and teachers) book the department labs
// (Lab 630, Lab 303, Lab 304). Two bookings of the same lab can never overlap.
package labbooking

import "time"

type Lab struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Labs are the bookable lab rooms of the department.
var Labs = []Lab{
	{ID: "lab-630", Name: "Lab 630"},
	{ID: "lab-303", Name: "Lab 303"},
	{ID: "lab-304", Name: "Lab 304"},
}

// Opening hours of the labs, in minutes after midnight (08:00 - 18:00).
const (
	OpenMinute   = 8 * 60
	CloseMinute  = 18 * 60
	MaxMinutes   = 3 * 60 // one booking can be at most 3 hours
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
	BookedByID   string    `json:"-"` // never sent to the browser
	BookedByName string    `json:"booked_by_name"`
	BookedByReg  string    `json:"booked_by_reg"`
	BookedByRole string    `json:"booked_by_role"`
	CreatedAt    time.Time `json:"created_at"`
}

// Caller comes from the verified JWT (user_id, role, reg_no) + the name from the DB.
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
	Batch      string `json:"batch"` // only teachers choose this; a CR always books for their own batch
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
	Free     map[string][]Slot `json:"free"` // lab id -> free time slots
}
