// Package routine - Authored by Afif Zaman Khan (2023331020)
// Service implementation for the Section A and Section B academic routine (data: routine31.go)
package routine

import (
	"fmt"
	"strings"
	"time"
)

type Service struct {
	sectionA map[int][]RoutinePeriod
	sectionB map[int][]RoutinePeriod
	gridA    map[string][]WeeklyGridCell
	gridB    map[string][]WeeklyGridCell
}

func NewService() *Service {
	s := &Service{
		sectionA: make(map[int][]RoutinePeriod),
		sectionB: make(map[int][]RoutinePeriod),
		gridA:    make(map[string][]WeeklyGridCell),
		gridB:    make(map[string][]WeeklyGridCell),
	}
	s.initializeRoutines()
	return s
}

// initializeRoutines builds the day lists and weekly grids from routine31.go.
func (s *Service) initializeRoutines() {
	s.sectionA, s.sectionB = buildDays(routineA), buildDays(routineB)
	s.gridA, s.gridB = buildGrid(routineA), buildGrid(routineB)
}

func (s *Service) GetDayRoutine(section string, day int) []RoutinePeriod {
	sec := strings.ToUpper(strings.TrimSpace(section))
	if sec != "A" && sec != "B" {
		sec = "B"
	}
	if day < 0 || day > 4 {
		return []RoutinePeriod{} // Friday/Saturday weekend
	}

	if sec == "A" {
		return s.sectionA[day]
	}
	return s.sectionB[day]
}

func (s *Service) GetWeeklyGrid(section string) map[string][]WeeklyGridCell {
	sec := strings.ToUpper(strings.TrimSpace(section))
	if sec != "A" && sec != "B" {
		sec = "B"
	}
	if sec == "A" {
		return s.gridA
	}
	return s.gridB
}

// GetCurrentClass calculates the live or next upcoming class based on current time
func (s *Service) GetCurrentClass(section string, now time.Time) CurrentClassResponse {
	sec := strings.ToUpper(strings.TrimSpace(section))
	if sec != "A" && sec != "B" {
		sec = "B"
	}

	weekday := int(now.Weekday())
	// In SUST, Academic days are Sunday (0) to Thursday (4)
	if weekday == 5 || weekday == 6 {
		return CurrentClassResponse{
			Section:   sec,
			Status:    "weekend",
			CheckedAt: now.Format(time.RFC3339),
		}
	}

	currentMin := now.Hour()*60 + now.Minute()
	classes := s.GetDayRoutine(sec, weekday)

	var current *RoutinePeriod
	var next *RoutinePeriod

	for i := range classes {
		c := &classes[i]
		if currentMin >= c.StartMin && currentMin < c.EndMin {
			current = c
		} else if currentMin < c.StartMin && next == nil {
			next = c
		}
	}

	status := "in_class"
	if current == nil {
		if currentMin >= 765 && currentMin <= 825 {
			status = "break" // Lunch break: 12:45 PM - 1:45 PM (765 to 825 mins)
		} else if next != nil {
			status = "between_classes"
		} else {
			status = "day_ended"
		}
	}

	return CurrentClassResponse{
		Section:      sec,
		CurrentClass: current,
		NextClass:    next,
		Status:       status,
		CheckedAt:    now.Format(time.RFC3339),
	}
}

// GetRoomAvailability checks which SUST CSE classrooms are occupied or free
func (s *Service) GetRoomAvailability(day int, minuteOfDay int) RoomAvailabilityResponse {
	dayNames := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"}
	dayName := "Weekend"
	if day >= 0 && day < len(dayNames) {
		dayName = dayNames[day]
	}

	busySet := make(map[string]bool)

	// Combine classes from both Section A and Section B to find occupied rooms
	checkClasses := func(classes []RoutinePeriod) {
		for _, c := range classes {
			if minuteOfDay >= c.StartMin && minuteOfDay < c.EndMin && c.Room != "" {
				busySet[c.Room] = true
			}
		}
	}

	if day >= 0 && day <= 4 {
		checkClasses(s.sectionA[day])
		checkClasses(s.sectionB[day])
	}

	var busyRooms []string
	var freeRooms []string

	for _, room := range AllClassrooms {
		if busySet[room] {
			busyRooms = append(busyRooms, room)
		} else {
			freeRooms = append(freeRooms, room)
		}
	}

	timeSlot := fmt.Sprintf("%02d:%02d", minuteOfDay/60, minuteOfDay%60)

	return RoomAvailabilityResponse{
		DayName:   dayName,
		TimeSlot:  timeSlot,
		FreeRooms: freeRooms,
		BusyRooms: busyRooms,
	}
}

func DayNameToIndex(name string) int {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "sunday", "sun":
		return 0
	case "monday", "mon":
		return 1
	case "tuesday", "tue":
		return 2
	case "wednesday", "wed":
		return 3
	case "thursday", "thu":
		return 4
	case "friday", "fri":
		return 5
	case "saturday", "sat":
		return 6
	default:
		return int(time.Now().Weekday())
	}
}

// CheckRoomBookingConflict checks if a proposed room is already occupied during a given period
func (s *Service) CheckRoomBookingConflict(day int, startMin, endMin int, room string) RoomConflictResponse {
	dayNames := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"}
	dayName := "Weekend"
	if day >= 0 && day < len(dayNames) {
		dayName = dayNames[day]
	}

	timeSpan := fmt.Sprintf("%02d:%02d - %02d:%02d", startMin/60, startMin%60, endMin/60, endMin%60)

	if day < 0 || day > 4 {
		return RoomConflictResponse{
			HasConflict: false,
			Room:        room,
			DayName:     dayName,
			TimeSpan:    timeSpan,
			Message:     "Weekend - all classrooms are vacant",
		}
	}

	checkConflict := func(classes []RoutinePeriod, sec string) (bool, string) {
		for _, c := range classes {
			if strings.EqualFold(c.Room, room) {
				if startMin < c.EndMin && endMin > c.StartMin {
					return true, fmt.Sprintf("Occupied by %s (%s) for Section %s [%s - %s]", c.CourseCode, c.Teacher, sec, c.Time, c.EndTime)
				}
			}
		}
		return false, ""
	}

	if conflict, reason := checkConflict(s.sectionA[day], "A"); conflict {
		return RoomConflictResponse{
			HasConflict: true,
			Room:        room,
			DayName:     dayName,
			TimeSpan:    timeSpan,
			Message:     reason,
		}
	}

	if conflict, reason := checkConflict(s.sectionB[day], "B"); conflict {
		return RoomConflictResponse{
			HasConflict: true,
			Room:        room,
			DayName:     dayName,
			TimeSpan:    timeSpan,
			Message:     reason,
		}
	}

	return RoomConflictResponse{
		HasConflict: false,
		Room:        room,
		DayName:     dayName,
		TimeSpan:    timeSpan,
		Message:     "Room is free and available for booking/study",
	}
}
