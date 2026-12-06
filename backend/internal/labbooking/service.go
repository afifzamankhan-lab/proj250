// Package labbooking - Authored by Usama (2023331088) - Day 7
package labbooking

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrForbidden    = errors.New("only Class Representatives and teachers can book a lab")
	ErrUnknownLab   = errors.New("lab must be Lab 630, Lab 303 or Lab 304")
	ErrBadDate      = errors.New("date must look like 2026-12-03")
	ErrPastDate     = errors.New("you cannot book a lab for a past date")
	ErrTooFar       = errors.New("labs can be booked at most 30 days ahead")
	ErrBadTime      = errors.New("time must be on the hour or half hour, e.g. 09:00 or 14:30")
	ErrOutsideHours = errors.New("labs are open from 08:00 to 18:00")
	ErrBadDuration  = errors.New("a booking must be between 30 minutes and 3 hours, and end after it starts")
	ErrStartPassed  = errors.New("that start time has already passed today")
	ErrBadPurpose   = errors.New("purpose must be between 3 and 100 characters")
	ErrBadCourse    = errors.New("course code must be at most 30 characters")
	ErrBadBatch     = errors.New("batch must be one of the running batches")
	ErrCannotCancel = errors.New("you can only cancel bookings you made")
)

// ConflictError is returned when the slot is already taken. It carries the
// booking that is in the way, so the CR can see who booked it and pick another time.
type ConflictError struct {
	With   Booking
	Reason string
}

func (e *ConflictError) Error() string { return e.Reason }

var dhaka = time.FixedZone("BDT", 6*60*60) // Bangladesh time, no tz database needed

type Service struct {
	store          Store
	crs            map[string]bool
	crCheck        func(regNo string) bool
	runningBatches []string
	now            func() time.Time
}

func NewService(store Store, crRegNos, runningBatches []string) *Service {
	crs := map[string]bool{}
	for _, r := range crRegNos {
		crs[strings.TrimSpace(r)] = true
	}
	return &Service{store: store, crs: crs, runningBatches: runningBatches, now: time.Now}
}

func isStaff(role string) bool { return role == "teacher" || role == "admin" }

func batchOf(regNo string) string {
	if len(regNo) >= 4 {
		return regNo[:4]
	}
	return ""
}

// PermissionsFor - the RBAC rule of lab booking in one place:
//   - teacher / admin      -> may book for any running batch
//   - CR (CR_REG_NOS)      -> may book only for their own batch
//   - every other student  -> can only VIEW the lab schedule
func (s *Service) PermissionsFor(c Caller) Permissions {
	switch {
	case isStaff(c.Role):
		return Permissions{CanBook: true, AllowedBatches: s.runningBatches}
	case c.Role == "student" && s.isCR(c.RegNo):
		return Permissions{CanBook: true, IsCR: true, AllowedBatches: []string{batchOf(c.RegNo)}}
	default:
		return Permissions{AllowedBatches: []string{}}
	}
}

// toMinutes turns "09:30" into 570. Only :00 and :30 are allowed (half-hour slots).
func toMinutes(hhmm string) (int, error) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil || len(hhmm) != 5 || (t.Minute() != 0 && t.Minute() != 30) {
		return 0, ErrBadTime
	}
	return t.Hour()*60 + t.Minute(), nil
}

func fromMinutes(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// overlaps: two time ranges [a1,a2) and [b1,b2) overlap if each starts before the other ends.
// 10:00-12:00 and 12:00-13:00 do NOT overlap (back-to-back is fine).
func overlaps(a1, a2, b1, b2 int) bool { return a1 < b2 && b1 < a2 }

func labName(id string) string {
	for _, l := range Labs {
		if l.ID == id {
			return l.Name
		}
	}
	return ""
}

func (s *Service) parseDate(date string) (time.Time, time.Time, error) {
	d, err := time.ParseInLocation("2006-01-02", date, dhaka)
	if err != nil {
		return d, d, ErrBadDate
	}
	now := s.now().In(dhaka)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, dhaka)
	return d, today, nil
}

// Book validates the request, then saves it only if the slot is free.
func (s *Service) Book(ctx context.Context, c Caller, req BookRequest) (*Booking, error) {
	perms := s.PermissionsFor(c)
	if !perms.CanBook {
		return nil, ErrForbidden
	}
	if labName(req.LabID) == "" {
		return nil, ErrUnknownLab
	}
	day, today, err := s.parseDate(req.Date)
	if err != nil {
		return nil, err
	}
	if day.Before(today) {
		return nil, ErrPastDate
	}
	if day.Sub(today) > MaxDaysAhead*24*time.Hour {
		return nil, ErrTooFar
	}
	start, err := toMinutes(req.Start)
	if err != nil {
		return nil, err
	}
	end, err := toMinutes(req.End)
	if err != nil {
		return nil, err
	}
	if start < OpenMinute || end > CloseMinute {
		return nil, ErrOutsideHours
	}
	if end <= start || end-start > MaxMinutes {
		return nil, ErrBadDuration
	}
	if day.Equal(today) {
		now := s.now().In(dhaka)
		if start <= now.Hour()*60+now.Minute() {
			return nil, ErrStartPassed
		}
	}
	purpose := cleanText(req.Purpose)
	if n := utf8.RuneCountInString(purpose); n < 3 || n > 100 {
		return nil, ErrBadPurpose
	}
	course := cleanText(req.CourseCode)
	if utf8.RuneCountInString(course) > 30 {
		return nil, ErrBadCourse
	}

	// A CR always books for the batch in their JWT; only teachers may choose.
	batch := perms.AllowedBatches[0]
	if isStaff(c.Role) {
		batch = strings.TrimSpace(req.Batch)
		if !contains(s.runningBatches, batch) {
			return nil, ErrBadBatch
		}
	}

	b := &Booking{LabID: req.LabID, Date: req.Date, Start: req.Start, End: req.End, Batch: batch,
		CourseCode: course, Purpose: purpose, BookedByID: c.UserID, BookedByName: c.Name,
		BookedByReg: c.RegNo, BookedByRole: c.Role}

	check := func(sameDay []Booking) error {
		for _, other := range sameDay {
			oStart, _ := toMinutes(other.Start)
			oEnd, _ := toMinutes(other.End)
			if !overlaps(start, end, oStart, oEnd) {
				continue
			}
			if other.LabID == b.LabID {
				return &ConflictError{With: other, Reason: fmt.Sprintf("%s is already booked %s-%s by %s (CSE %s). Please pick another time or another lab.",
					labName(other.LabID), other.Start, other.End, other.BookedByName, other.Batch[2:])}
			}
			if other.Batch == b.Batch {
				return &ConflictError{With: other, Reason: fmt.Sprintf("CSE %s already has %s booked %s-%s. One batch cannot be in two labs at once.",
					other.Batch[2:], labName(other.LabID), other.Start, other.End)}
			}
		}
		return nil
	}
	if err := s.store.CreateChecked(ctx, b, check); err != nil {
		return nil, err
	}
	return b, nil
}

// Cancel: CRs can cancel their own bookings; teachers/admins can cancel any.
func (s *Service) Cancel(ctx context.Context, c Caller, id string) error {
	b, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !isStaff(c.Role) && b.BookedByID != c.UserID {
		return ErrCannotCancel
	}
	return s.store.Delete(ctx, id)
}

// Day returns every booking of one date (all logged-in users can see the lab
// schedule) and the free slots of each lab.
func (s *Service) Day(ctx context.Context, date string) (*DaySchedule, error) {
	if _, _, err := s.parseDate(date); err != nil {
		return nil, err
	}
	list, err := s.store.ListByDate(ctx, date)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []Booking{}
	}
	out := &DaySchedule{Date: date, Labs: Labs, Bookings: list, Free: map[string][]Slot{}}
	for _, l := range Labs {
		out.Free[l.ID] = freeSlots(l.ID, list)
	}
	return out, nil
}

// freeSlots walks the day from 08:00 to 18:00 and collects the gaps between bookings.
func freeSlots(labID string, bookings []Booking) []Slot {
	slots := []Slot{}
	cursor := OpenMinute
	for _, b := range bookings { // already sorted by lab, then start time
		if b.LabID != labID {
			continue
		}
		st, _ := toMinutes(b.Start)
		en, _ := toMinutes(b.End)
		if st > cursor {
			slots = append(slots, Slot{fromMinutes(cursor), fromMinutes(st)})
		}
		if en > cursor {
			cursor = en
		}
	}
	if cursor < CloseMinute {
		slots = append(slots, Slot{fromMinutes(cursor), fromMinutes(CloseMinute)})
	}
	return slots
}

func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// SetCRChecker (Usama): CRs now live in the database and change every year.
// When set, this is asked instead of the fixed CR_REG_NOS list.
func (s *Service) SetCRChecker(isCR func(regNo string) bool) { s.crCheck = isCR }

func (s *Service) isCR(regNo string) bool {
	if s.crCheck != nil {
		return s.crCheck(regNo)
	}
	return s.crs[regNo]
}
