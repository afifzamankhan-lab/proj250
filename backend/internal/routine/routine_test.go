// Package routine - Authored by Afif Zaman Khan (2023331020)
package routine

import (
	"testing"
	"time"
)

func TestRoutineInitialization(t *testing.T) {
	svc := NewService()

	// Section B (even rolls) on Sunday: Software Engineering, periods 4-5 in Room 629.
	found := false
	for _, c := range svc.GetDayRoutine("B", 0) {
		if c.CourseCode == "CSE 0613 3141" {
			found = true
			if c.Room != "Room 629" || c.Time != "11:15 AM" || c.EndTime != "12:45 PM" || c.Type != TypeTheory {
				t.Errorf("unexpected 3141 slot: %+v", c)
			}
		}
	}
	if !found {
		t.Fatal("expected CSE 0613 3141 in Section B Sunday routine")
	}

	// Every weekly grid row covers exactly 9 columns (periods 1-5, lunch, periods 7-9).
	for _, sec := range []string{"A", "B"} {
		for day, cells := range svc.GetWeeklyGrid(sec) {
			total := 0
			for _, c := range cells {
				total += c.ColSpan
			}
			if total != 9 {
				t.Errorf("section %s %s: grid has %d columns, want 9", sec, day, total)
			}
		}
	}
}

func TestCurrentClassDetector(t *testing.T) {
	svc := NewService()

	// Sunday 18 Oct 2026, 11:30 AM: Section B is in CSE 0613 3141 (11:15 - 12:45).
	res := svc.GetCurrentClass("B", time.Date(2026, 10, 18, 11, 30, 0, 0, time.UTC))
	if res.Status != "in_class" || res.CurrentClass == nil || res.CurrentClass.CourseCode != "CSE 0613 3141" {
		t.Errorf("expected in_class CSE 0613 3141, got %s %+v", res.Status, res.CurrentClass)
	}
	// Friday is the weekend.
	if r := svc.GetCurrentClass("B", time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC)); r.Status != "weekend" {
		t.Errorf("expected weekend status, got %s", r.Status)
	}
}

func TestRoomAvailability(t *testing.T) {
	svc := NewService()

	// Sunday 9:30 AM: Section A has the Database System Lab in Lab 630.
	res := svc.GetRoomAvailability(0, 570)
	busy := map[string]bool{}
	for _, r := range res.BusyRooms {
		busy[r] = true
	}
	if !busy["Lab 630"] || busy["Gallery 2"] {
		t.Errorf("busy rooms: %v", res.BusyRooms)
	}
}

func TestRoomBookingConflict(t *testing.T) {
	svc := NewService()

	if c := svc.CheckRoomBookingConflict(0, 540, 630, "Lab 630"); !c.HasConflict {
		t.Error("expected Lab 630 to be taken on Sunday 9:00-10:30 AM")
	}
	if c := svc.CheckRoomBookingConflict(0, 540, 630, "Lab 304"); c.HasConflict {
		t.Error("expected Lab 304 to be free on Sunday 9:00-10:30 AM")
	}
}
