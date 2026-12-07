// Package routine - CSE 23, 3/1 (session 2023-24) class routine (Afif Zaman Khan, 2023331020)
//
// The official routine is one short table: which course is in which room, on
// which day, from which period to which period. Everything else (the day list
// with times, the weekly grid, the "now in class" banner, the free-room check)
// is worked out from this table, so a new routine means editing only this file.
package routine

import "fmt"

// Semester and Session are shown on the weekly routine.
const (
	Semester = "3/1 (3rd Year, 1st Semester)"
	Session  = "2023–2024"
)

// AllClassrooms are the rooms used by the routine (for the free-room check).
var AllClassrooms = []string{"Gallery 2", "Room 629", "Lab 303", "Lab 304", "Lab 630"}

// periodStart: minutes from midnight. Period 6 (12:45-1:45) is the lunch break.
var periodStart = map[int]int{1: 540, 2: 585, 3: 630, 4: 675, 5: 720, 7: 825, 8: 870, 9: 915}

const periodLength = 45

// Course of the 3/1 semester: code -> title. Codes ending in an even number are labs.
var Courses31 = []struct {
	Code, Title string
	Credits     float64
}{
	{"CSE 0612 3163", "Database System", 3},
	{"CSE 0612 3164", "Database System Lab", 1.5},
	{"CSE 0613 3135", "Operating System and System Programming", 3},
	{"CSE 0613 3136", "Operating System and System Programming Lab", 1.5},
	{"CSE 0613 3141", "Software Engineering and Design Patterns", 3},
	{"CSE 0613 3142", "Software Engineering and Design Patterns Lab", 1.5},
	{"CSE 0619 3193", "Artificial Intelligence", 3},
	{"CSE 0619 3194", "Artificial Intelligence Lab", 1.5},
	{"CSE 0714 3177", "Microprocessor and Embedded System", 3},
	{"CSE 0714 3178", "Microprocessor and Embedded System Lab", 1.5},
}

// slot = one class in the routine. Day: 0 Sunday ... 4 Thursday.
type slot struct {
	Day, From, To       int // periods, e.g. 1 to 2
	Code, Room, Teacher string
}

var routineA = []slot{
	{0, 1, 2, "CSE 0612 3164", "Lab 630", "HAC"},
	{0, 4, 5, "CSE 0613 3141", "Room 629", "AAT"},
	{0, 7, 7, "CSE 0613 3135", "Gallery 2", "MM"},
	{0, 8, 9, "CSE 0619 3193", "Room 629", "MSI"},
	{1, 1, 2, "CSE 0612 3164", "Lab 630", "HAC"},
	{1, 5, 5, "CSE 0613 3141", "Room 629", "AAT"},
	{1, 7, 7, "CSE 0612 3163", "Gallery 2", "HAC"},
	{1, 8, 8, "CSE 0714 3177", "Gallery 2", "FIF"},
	{2, 1, 3, "CSE 0714 3178", "Lab 303", "FIF"},
	{2, 4, 5, "CSE 0613 3135", "Gallery 2", "MM"},
	{2, 7, 9, "CSE 0619 3194", "Lab 304", "MSI"},
	{3, 1, 2, "CSE 0612 3163", "Gallery 2", "HAC"},
	{3, 3, 3, "CSE 0619 3193", "Gallery 2", "MSI"},
	{3, 7, 9, "CSE 0613 3142", "Lab 303", "AAT"},
	{4, 2, 3, "CSE 0714 3177", "Gallery 2", "FIF"},
	{4, 7, 9, "CSE 0613 3136", "Lab 630", "MM"},
}

var routineB = []slot{
	{0, 4, 5, "CSE 0613 3141", "Room 629", "AAT"},
	{0, 7, 7, "CSE 0613 3135", "Gallery 2", "MM"},
	{0, 8, 9, "CSE 0619 3193", "Room 629", "MSI"},
	{1, 1, 3, "CSE 0714 3178", "Lab 303", "FIF"},
	{1, 5, 5, "CSE 0613 3141", "Room 629", "AAT"},
	{1, 7, 7, "CSE 0612 3163", "Gallery 2", "HAC"},
	{1, 8, 8, "CSE 0714 3177", "Gallery 2", "FIF"},
	{2, 1, 2, "CSE 0612 3164", "Lab 630", "HAC"},
	{2, 4, 5, "CSE 0613 3135", "Gallery 2", "MM"},
	{2, 7, 9, "CSE 0613 3136", "Lab 630", "MM"},
	{3, 1, 2, "CSE 0612 3163", "Gallery 2", "HAC"},
	{3, 3, 3, "CSE 0619 3193", "Gallery 2", "MSI"},
	{3, 7, 9, "CSE 0619 3194", "Lab 304", "MSI"},
	{4, 2, 3, "CSE 0714 3177", "Gallery 2", "FIF"},
	{4, 4, 5, "CSE 0612 3164", "Lab 630", "HAC"},
	{4, 7, 9, "CSE 0613 3142", "Lab 303", "AAT"},
}

func courseTitle(code string) string {
	for _, c := range Courses31 {
		if c.Code == code {
			return c.Title
		}
	}
	return code
}

func isLab(code string) bool { return (code[len(code)-1]-'0')%2 == 0 }

// clock turns 570 into "09:30 AM".
func clock(min int) string {
	h, m := min/60, min%60
	suffix := "AM"
	if h >= 12 {
		suffix = "PM"
	}
	if h > 12 {
		h -= 12
	}
	return fmt.Sprintf("%02d:%02d %s", h, m, suffix)
}

func (sl slot) period() RoutinePeriod {
	start, end := periodStart[sl.From], periodStart[sl.To]+periodLength
	label := fmt.Sprintf("Period %d", sl.From)
	if sl.To != sl.From {
		label = fmt.Sprintf("Periods %d–%d", sl.From, sl.To)
	}
	t := TypeTheory
	if isLab(sl.Code) {
		t = TypeLab
	}
	return RoutinePeriod{Time: clock(start), EndTime: clock(end), Course: courseTitle(sl.Code), CourseCode: sl.Code,
		Room: sl.Room, Teacher: sl.Teacher, Type: t, Periods: label, StartMin: start, EndMin: end}
}

// buildDays: day -> classes in time order.
func buildDays(slots []slot) map[int][]RoutinePeriod {
	days := map[int][]RoutinePeriod{}
	for _, sl := range slots { // the table is already in day and time order
		days[sl.Day] = append(days[sl.Day], sl.period())
	}
	return days
}

// buildGrid: one row per day, 9 columns (periods 1-5, lunch, periods 7-9).
func buildGrid(slots []slot) map[string][]WeeklyGridCell {
	names := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"}
	grid := map[string][]WeeklyGridCell{}
	for day, name := range names {
		row := []WeeklyGridCell{}
		for p := 1; p <= 9; {
			if p == 6 {
				row = append(row, WeeklyGridCell{Title: "Lunch Break", Type: TypeBreak, ColSpan: 1})
				p++
				continue
			}
			var found *slot
			for i := range slots {
				if slots[i].Day == day && slots[i].From == p {
					found = &slots[i]
				}
			}
			if found != nil {
				cell := WeeklyGridCell{Title: found.Code, Room: found.Room, Teacher: found.Teacher, Type: TypeTheory, ColSpan: found.To - found.From + 1}
				if isLab(found.Code) {
					cell.Type = TypeLab
				}
				row = append(row, cell)
				p = found.To + 1
				continue
			}
			// empty period: join it with the previous empty cell
			if n := len(row); n > 0 && row[n-1].Type == TypeEmpty && p != 7 {
				row[n-1].ColSpan++
			} else {
				row = append(row, WeeklyGridCell{Title: "—", Type: TypeEmpty, ColSpan: 1})
			}
			p++
		}
		grid[name] = row
	}
	return grid
}
