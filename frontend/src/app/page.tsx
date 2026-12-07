"use client";

import React, { useState, useCallback, useEffect } from "react";
import {
  checkBackendHealth,
  fetchLiveCurrentClass,
  fetchLiveAttendance,
  fetchRoomConflict,
  fetchCourseDetails,
  submitLabAssignment,
  loginRequest,
  signupRequest,
  updateProfileRequest,
  fetchStudentsDirectory,
  logoutRequest,
  restoreSession,
  AuthUser,
  LiveCurrentClass,
  LiveAttendanceProfile,
  LiveRoomConflict,
  CourseDetailResponse,
} from "@/lib/api";
import NoticeBoard from "@/components/NoticeBoard"; // Day 6 (Afif)
import TeacherPanel from "@/components/TeacherPanel"; // Day 7 (Afif)
import CRElection from "@/components/CRElection"; // Afif: students vote for their CR
import CourseDetailModal from "@/components/CourseDetailModal"; // Day 3 (Afif)
import StudentClassroom from "@/components/StudentClassroom"; // Day 7 (Afif)
import AccountSettings from "@/components/AccountSettings"; // Day 6 (Usama)
import ForgotPassword from "@/components/ForgotPassword"; // Day 6 (Usama)
import { sendSignupCodeRequest, signupOtpEnabled, teacherSignupRequest } from "@/lib/security"; // signup email OTP (Afif)
import CRPanel from "@/components/CRPanel"; // Day 7 (Usama)

// ─── TYPES ─────────────────────────────────────────────────────────────────────

type View = "loading" | "landing" | "login" | "signup" | "semester-select" | "dashboard" | "teacher";

// Afif: what page this tab is on, so a refresh opens the same page again.
// sessionStorage is per tab and is cleared when the tab is closed.
const NAV_KEY = "sust-nav";
const TAB_KEY = "sust-tab";
function saveNav(key: string, value: unknown) {
  try {
    sessionStorage.setItem(key, JSON.stringify(value));
  } catch {
    /* storage blocked: refresh just goes to the start page */
  }
}
function readNav<T>(key: string): T | null {
  try {
    const raw = sessionStorage.getItem(key);
    return raw ? (JSON.parse(raw) as T) : null;
  } catch {
    return null;
  }
}
function clearNav() {
  try {
    [NAV_KEY, TAB_KEY, "sust-teacher-tab", "sust-teacher-course"].forEach(k => sessionStorage.removeItem(k));
  } catch {
    /* nothing saved */
  }
}
type DashTab = "schedule" | "courses" | "transcript" | "profile" | "notices" | "classroom" | "settings" | "crpanel" | "election";

interface User {
  id: string;
  name: string;
  registration: string;
  role: string;
  email: string;
  semester: number;
  currentSemester: string;
  cgpa: number | null;
  batch: string;
  batchLabel: string;
  session: string;
  section: string;
  department: string;
  hallName: string;
  phone: string;
  authProvider: string;
  designation?: string; // Day 7: teachers only
}

interface WeekSlot {
  day: number; // 0=Sun, 1=Mon, 2=Tue, 3=Wed, 4=Thu (BD weekdays)
  startTime: string;
  endTime: string;
  room: string;
}

interface Course {
  code: string;
  name: string;
  credits: number;
  teacher: string;
  type: "theory" | "lab";
  schedule?: WeekSlot[];
}

interface ScheduleEntry {
  time: string;
  endTime: string;
  course: string;
  courseCode: string;
  room: string;
  teacher: string;
  type: "theory" | "lab";
  periods?: string;
}

const BD_DAY_NAMES = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
const BD_DAY_NAMES_SHORT = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

interface SemesterInfo {
  number: number;
  term: string;
  session: string;
  status: "completed" | "current";
  gpa: number;
  credits: number;
  courseCount: number;
  courses: { code: string; name: string; credits: number; grade: string; points: number; teacher: string; type: "theory" | "lab" }[];
}

// ─── AUTH → UI USER ────────────────────────────────────────────────────────────
// SECURITY: there are NO passwords in this file any more. Earlier, a STUDENTS list
// with plain-text passwords was shipped inside the JS bundle (visible in DevTools →
// Sources). Now the Go backend checks the password (bcrypt) and returns a JWT.

// Display-only CGPA for seeded accounts (never sensitive data).
const DEMO_CGPA: Record<string, number> = {
  "2021331020": 3.81,
  "2022331020": 3.76,
  "2023331020": 3.72,
  "2023331088": 3.65,
  "2024331020": 3.74,
};

const REG_PATTERN = /^(2021|2022|2023|2024|2025)331\d{3}$/; // same rule as Go backend (auth/validation.go)

function getBatchMeta(reg: string) {
  const year = reg.slice(0, 4);
  const map: Record<string, { batchLabel: string; session: string; semester: number; currentSemester: string }> = {
    "2021": { batchLabel: "CSE 21", session: "2021–2022", semester: 8, currentSemester: "8th Semester (4/2)" },
    "2022": { batchLabel: "CSE 22", session: "2022–2023", semester: 6, currentSemester: "6th Semester (3/2)" },
    "2023": { batchLabel: "CSE 23", session: "2023–2024", semester: 4, currentSemester: "4th Semester (2/2)" },
    "2024": { batchLabel: "CSE 24", session: "2024–2025", semester: 2, currentSemester: "2nd Semester (1/2)" },
    "2025": { batchLabel: "CSE 25", session: "2025–2026", semester: 1, currentSemester: "1st Semester (1/1)" },
  };
  return map[year] ?? { batchLabel: "CSE 23", session: "2023–2024", semester: 4, currentSemester: "4th Semester (2/2)" };
}

function toUiUser(u: AuthUser): User {
  const st = u.student;
  const reg = st?.reg_no ?? "";
  const fallback = getBatchMeta(reg);
  return {
    id: u.id,
    name: st?.full_name ?? u.teacher?.full_name ?? u.email,
    registration: reg,
    role: u.role,
    email: u.email,
    semester: st?.semester_number ?? fallback.semester,
    currentSemester: st?.current_semester || fallback.currentSemester,
    cgpa: DEMO_CGPA[reg] ?? null,
    batch: st?.batch ?? (reg.slice(0, 4) || "2023"),
    batchLabel: st?.batch_label ?? fallback.batchLabel,
    session: st?.session ?? fallback.session,
    section: st?.section ?? getSectionByReg(reg),
    department: st?.department ?? "Computer Science & Engineering",
    hallName: st?.hall_name ?? "Shah Paran Hall",
    phone: st?.phone ?? "",
    authProvider: st?.auth_provider ?? "local",
    designation: u.teacher?.designation,
  };
}

// 4th Semester (Current 2nd Year, 2nd Semester) Active 10 Courses with Timetable
// 4th Semester (Current 2nd Year, 2nd Semester - 2/2 Session 2023–24) Official Enrolled Courses
const COURSES_4TH: Course[] = [
  {
    code: "CSE 0541 2257",
    name: "Data Structures and Algorithms",
    credits: 3.0,
    teacher: "MJI (Md. Jahidul Islam)",
    type: "theory",
  },
  {
    code: "CSE 0541 2258",
    name: "Data Structures and Algorithms Sessional",
    credits: 1.5,
    teacher: "MJI (Md. Jahidul Islam)",
    type: "lab",
  },
  {
    code: "CSE 0612 2260",
    name: "Object Oriented Programming Sessional",
    credits: 1.5,
    teacher: "MMH (Prof. Dr. Mohammad Masudur Rahman)",
    type: "lab",
  },
  {
    code: "CSE 0613 2234",
    name: "Database Management Systems Sessional",
    credits: 1.5,
    teacher: "MHM (Md. Habibur Rahman)",
    type: "lab",
  },
  {
    code: "CSE 0613 2247",
    name: "Discrete Mathematics & Computational Structures",
    credits: 3.0,
    teacher: "MSC (Md. Saiful Islam)",
    type: "theory",
  },
  {
    code: "CSE 0688 2292",
    name: "Web Technologies & Software Development Project",
    credits: 1.5,
    teacher: "FIF (Fahim Ishrak)",
    type: "lab",
  },
  {
    code: "EEE 0714 2201D",
    name: "Electrical Technology & Circuit Analysis",
    credits: 3.0,
    teacher: "Dept. of EEE",
    type: "theory",
  },
  {
    code: "EEE 0714 2202D",
    name: "Electrical Technology Sessional",
    credits: 1.5,
    teacher: "Dept. of EEE",
    type: "lab",
  },
  {
    code: "MAT 0541 2204D",
    name: "Numerical Analysis & Complex Variables",
    credits: 3.0,
    teacher: "Dept. of Mathematics (MAT)",
    type: "theory",
  },
  {
    code: "MAT 0541 1011D",
    name: "Differential Equations & Coordinate Geometry",
    credits: 3.0,
    teacher: "Dept. of Mathematics (MAT)",
    type: "theory",
  },
];

const ALL_SEMESTERS: SemesterInfo[] = [
  {
    number: 1,
    term: "1st Year, 1st Semester (1/1)",
    session: "2023",
    status: "completed",
    gpa: 3.75,
    credits: 16.5,
    courseCount: 6,
    courses: [
      { code: "CSE-1101", name: "Introduction to Computing", credits: 3.0, grade: "A", points: 4.0, teacher: "Dr. M. Rezaul Karim", type: "theory" },
      { code: "CSE-1102", name: "Programming Fundamentals", credits: 3.0, grade: "A-", points: 3.7, teacher: "Md. Saiful Islam", type: "theory" },
      { code: "CSE-1103", name: "Programming Fundamentals Lab", credits: 1.5, grade: "A", points: 4.0, teacher: "Md. Saiful Islam", type: "lab" },
      { code: "MATH-1101", name: "Calculus & Differential Equations", credits: 3.0, grade: "B+", points: 3.3, teacher: "Dr. Farzana Ahmed", type: "theory" },
      { code: "PHY-1101", name: "Physics (Electricity & Magnetism)", credits: 3.0, grade: "A-", points: 3.7, teacher: "Dr. Mohammad Ali", type: "theory" },
      { code: "EEE-1101", name: "Basic Electrical Engineering", credits: 3.0, grade: "B+", points: 3.3, teacher: "Dr. Kazi Tanvir", type: "theory" },
    ],
  },
  {
    number: 2,
    term: "1st Year, 2nd Semester (1/2)",
    session: "2023–2024",
    status: "completed",
    gpa: 3.68,
    credits: 18.0,
    courseCount: 7,
    courses: [
      { code: "CSE-1201", name: "Object Oriented Programming (Java)", credits: 3.0, grade: "A", points: 4.0, teacher: "Dr. Forhad Rabbi", type: "theory" },
      { code: "CSE-1202", name: "Object Oriented Programming Lab", credits: 1.5, grade: "A", points: 4.0, teacher: "Dr. Forhad Rabbi", type: "lab" },
      { code: "CSE-1203", name: "Discrete Mathematics", credits: 3.0, grade: "A-", points: 3.7, teacher: "Dr. Sadia Sultana", type: "theory" },
      { code: "MATH-1201", name: "Linear Algebra & Matrices", credits: 3.0, grade: "B+", points: 3.3, teacher: "Dr. Farzana Ahmed", type: "theory" },
      { code: "STAT-1201", name: "Probability & Statistics", credits: 3.0, grade: "A-", points: 3.7, teacher: "Dr. Rashedul Islam", type: "theory" },
      { code: "HUM-1201", name: "English Language & Communication", credits: 2.0, grade: "A", points: 4.0, teacher: "Ms. Nasrin Akter", type: "theory" },
      { code: "CSE-1204", name: "Digital Logic Design", credits: 2.5, grade: "B+", points: 3.3, teacher: "Dr. Enamul Hossain", type: "theory" },
    ],
  },
  {
    number: 3,
    term: "2nd Year, 1st Semester (2/1)",
    session: "2024",
    status: "completed",
    gpa: 3.72,
    credits: 19.5,
    courseCount: 8,
    courses: [
      { code: "CSE-2101", name: "Computer Networks & Protocols", credits: 3.0, grade: "A", points: 4.0, teacher: "Dr. Amitabha Chakrabarty", type: "theory" },
      { code: "CSE-2102", name: "Computer Networks Lab", credits: 1.5, grade: "A-", points: 3.7, teacher: "Dr. Amitabha Chakrabarty", type: "lab" },
      { code: "CSE-2103", name: "Database Systems", credits: 3.0, grade: "A", points: 4.0, teacher: "Dr. Md. Ahsan Ullah", type: "theory" },
      { code: "CSE-2104", name: "Database Systems Lab", credits: 1.5, grade: "A", points: 4.0, teacher: "Dr. Md. Ahsan Ullah", type: "lab" },
      { code: "CSE-2105", name: "Operating Systems Principles", credits: 3.0, grade: "A-", points: 3.7, teacher: "Dr. Enamul Hossain", type: "theory" },
      { code: "MATH-2101", name: "Complex Variables & Transforms", credits: 3.0, grade: "B+", points: 3.3, teacher: "Dr. Farzana Ahmed", type: "theory" },
      { code: "CSE-2106", name: "Software Engineering & Architecture", credits: 3.0, grade: "A-", points: 3.7, teacher: "Dr. Forhad Rabbi", type: "theory" },
      { code: "CSE-2107", name: "Software Engineering Project Lab", credits: 1.5, grade: "A", points: 4.0, teacher: "Dr. Forhad Rabbi", type: "lab" },
    ],
  },
  {
    number: 4,
    term: "2nd Year, 2nd Semester (2/2)",
    session: "2024–2025",
    status: "current",
    gpa: 3.72,
    credits: 20.75,
    courseCount: 10,
    courses: COURSES_4TH.map(c => ({
      code: c.code,
      name: c.name,
      credits: c.credits,
      grade: "Enrolled",
      points: 0,
      teacher: c.teacher,
      type: c.type,
    })),
  },
];

// ─── OFFICIAL 2/2 (SESSION 2023–24) TIMETABLES ────────────────────────────────

function getSectionByReg(reg: string): "A" | "B" {
  const digits = reg.replace(/\D/g, "");
  if (!digits) return "B";
  const last2 = parseInt(digits.slice(-2), 10);
  if (isNaN(last2)) return "B";
  return last2 % 2 === 0 ? "B" : "A"; // Even = Section B, Odd = Section A
}

interface RoutinePeriod {
  time: string;
  endTime: string;
  course: string;
  courseCode: string;
  room: string;
  teacher: string;
  type: "theory" | "lab";
  periods: string;
}

const SECTION_A_ROUTINE: Record<number, RoutinePeriod[]> = {
  // Sunday (0)
  0: [
    { time: "09:00 AM", endTime: "10:30 AM", course: "Object Oriented Programming Sessional", courseCode: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", periods: "Periods 1–2 (9:00 - 10:30 AM)" },
    { time: "10:30 AM", endTime: "12:45 PM", course: "Data Structures and Algorithms Sessional", courseCode: "CSE 0541 2258", room: "Room 630", teacher: "MJI", type: "lab", periods: "Periods 3–5 (10:30 AM - 12:45 PM)" },
    { time: "01:45 PM", endTime: "02:30 PM", course: "Data Structures and Algorithms", courseCode: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Differential Equations & Coordinate Geometry", courseCode: "MAT 0541 1011D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Monday (1)
  1: [
    { time: "10:30 AM", endTime: "12:45 PM", course: "Electrical Technology Sessional", courseCode: "EEE 0714 2202D", room: "Room EEE", teacher: "EEE", type: "lab", periods: "Periods 3–5 (10:30 AM - 12:45 PM)" },
    { time: "01:45 PM", endTime: "02:30 PM", course: "Electrical Technology & Circuits", courseCode: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "02:30 PM", endTime: "03:15 PM", course: "Numerical Analysis & Statistics", courseCode: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 8 (2:30 - 3:15 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Discrete Mathematics & Computational Structures", courseCode: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Tuesday (2)
  2: [
    { time: "11:15 AM", endTime: "12:45 PM", course: "Object Oriented Programming Sessional", courseCode: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", periods: "Periods 4–5 (11:15 AM - 12:45 PM)" },
    { time: "01:45 PM", endTime: "02:30 PM", course: "Data Structures and Algorithms", courseCode: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "02:30 PM", endTime: "03:15 PM", course: "Numerical Analysis & Statistics", courseCode: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 8 (2:30 - 3:15 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Discrete Mathematics & Computational Structures", courseCode: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Wednesday (3)
  3: [
    { time: "01:45 PM", endTime: "02:30 PM", course: "Electrical Technology & Circuits", courseCode: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "02:30 PM", endTime: "03:15 PM", course: "Numerical Analysis & Statistics", courseCode: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 8 (2:30 - 3:15 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Discrete Mathematics & Computational Structures", courseCode: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Thursday (4)
  4: [
    { time: "09:00 AM", endTime: "11:15 AM", course: "Database Management Systems Sessional", courseCode: "CSE 0613 2234", room: "Room 304", teacher: "MHM", type: "lab", periods: "Periods 1–3 (9:00 - 11:15 AM)" },
    { time: "01:45 PM", endTime: "04:00 PM", course: "Web Technologies & Software Development Project", courseCode: "CSE 0688 2292", room: "Room 630", teacher: "FIF", type: "lab", periods: "Periods 7–9 (1:45 - 4:00 PM)" },
  ],
};

const SECTION_B_ROUTINE: Record<number, RoutinePeriod[]> = {
  // Sunday (0)
  0: [
    { time: "10:30 AM", endTime: "12:45 PM", course: "Electrical Technology Sessional", courseCode: "EEE 0714 2202D", room: "Room EEE", teacher: "EEE", type: "lab", periods: "Periods 3–5 (10:30 AM - 12:45 PM)" },
    { time: "01:45 PM", endTime: "02:30 PM", course: "Data Structures and Algorithms", courseCode: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Differential Equations & Coordinate Geometry", courseCode: "MAT 0541 1011D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Monday (1)
  1: [
    { time: "09:00 AM", endTime: "10:30 AM", course: "Object Oriented Programming Sessional", courseCode: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", periods: "Periods 1–2 (9:00 - 10:30 AM)" },
    { time: "10:30 AM", endTime: "12:45 PM", course: "Data Structures and Algorithms Sessional", courseCode: "CSE 0541 2258", room: "Room 630", teacher: "MJI", type: "lab", periods: "Periods 3–5 (10:30 AM - 12:45 PM)" },
    { time: "01:45 PM", endTime: "02:30 PM", course: "Electrical Technology & Circuits", courseCode: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "02:30 PM", endTime: "03:15 PM", course: "Numerical Analysis & Statistics", courseCode: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 8 (2:30 - 3:15 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Discrete Mathematics & Computational Structures", courseCode: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Tuesday (2)
  2: [
    { time: "01:45 PM", endTime: "02:30 PM", course: "Data Structures and Algorithms", courseCode: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "02:30 PM", endTime: "03:15 PM", course: "Numerical Analysis & Statistics", courseCode: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 8 (2:30 - 3:15 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Discrete Mathematics & Computational Structures", courseCode: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Wednesday (3)
  3: [
    { time: "01:45 PM", endTime: "02:30 PM", course: "Electrical Technology & Circuits", courseCode: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", periods: "Period 7 (1:45 - 2:30 PM)" },
    { time: "02:30 PM", endTime: "03:15 PM", course: "Numerical Analysis & Statistics", courseCode: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", periods: "Period 8 (2:30 - 3:15 PM)" },
    { time: "03:15 PM", endTime: "04:00 PM", course: "Discrete Mathematics & Computational Structures", courseCode: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", periods: "Period 9 (3:15 - 4:00 PM)" },
  ],
  // Thursday (4)
  4: [
    { time: "09:00 AM", endTime: "11:15 AM", course: "Web Technologies & Software Development Project", courseCode: "CSE 0688 2292", room: "Room 630", teacher: "FIF", type: "lab", periods: "Periods 1–3 (9:00 - 11:15 AM)" },
    { time: "11:15 AM", endTime: "12:45 PM", course: "Object Oriented Programming Sessional", courseCode: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", periods: "Periods 4–5 (11:15 AM - 12:45 PM)" },
    { time: "01:45 PM", endTime: "04:00 PM", course: "Database Management Systems Sessional", courseCode: "CSE 0613 2234", room: "Room 304", teacher: "MHM", type: "lab", periods: "Periods 7–9 (1:45 - 4:00 PM)" },
  ],
};

// Full Weekly Timetable Grid Matrix for Section A and Section B
interface GridCell {
  title: string;
  room?: string;
  teacher?: string;
  type: "lab" | "theory" | "break" | "empty";
  colSpan: number;
}

const WEEKLY_GRID_A: Record<string, GridCell[]> = {
  "Sunday": [
    { title: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", colSpan: 2 },
    { title: "CSE 0541 2258", room: "Room 630", teacher: "MJI", type: "lab", colSpan: 3 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", colSpan: 1 },
    { title: "—", type: "empty", colSpan: 1 },
    { title: "MAT 0541 1011D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
  ],
  "Monday": [
    { title: "—", type: "empty", colSpan: 2 },
    { title: "EEE 0714 2202D", room: "Room EEE", teacher: "EEE", type: "lab", colSpan: 3 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", colSpan: 1 },
    { title: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
    { title: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", colSpan: 1 },
  ],
  "Tuesday": [
    { title: "—", type: "empty", colSpan: 3 },
    { title: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", colSpan: 2 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", colSpan: 1 },
    { title: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
    { title: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", colSpan: 1 },
  ],
  "Wednesday": [
    { title: "—", type: "empty", colSpan: 5 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", colSpan: 1 },
    { title: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
    { title: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", colSpan: 1 },
  ],
  "Thursday": [
    { title: "CSE 0613 2234", room: "Room 304", teacher: "MHM", type: "lab", colSpan: 3 },
    { title: "—", type: "empty", colSpan: 2 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "CSE 0688 2292", room: "Room 630", teacher: "FIF", type: "lab", colSpan: 3 },
  ],
};

const WEEKLY_GRID_B: Record<string, GridCell[]> = {
  "Sunday": [
    { title: "—", type: "empty", colSpan: 2 },
    { title: "EEE 0714 2202D", room: "Room EEE", teacher: "EEE", type: "lab", colSpan: 3 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", colSpan: 1 },
    { title: "—", type: "empty", colSpan: 1 },
    { title: "MAT 0541 1011D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
  ],
  "Monday": [
    { title: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", colSpan: 2 },
    { title: "CSE 0541 2258", room: "Room 630", teacher: "MJI", type: "lab", colSpan: 3 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", colSpan: 1 },
    { title: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
    { title: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", colSpan: 1 },
  ],
  "Tuesday": [
    { title: "—", type: "empty", colSpan: 5 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "CSE 0541 2257", room: "Gallery 2", teacher: "MJI", type: "theory", colSpan: 1 },
    { title: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
    { title: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", colSpan: 1 },
  ],
  "Wednesday": [
    { title: "—", type: "empty", colSpan: 5 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "EEE 0714 2201D", room: "Room 629", teacher: "EEE", type: "theory", colSpan: 1 },
    { title: "MAT 0541 2204D", room: "Room 629", teacher: "MAT", type: "theory", colSpan: 1 },
    { title: "CSE 0613 2247", room: "Gallery 2", teacher: "MSC", type: "theory", colSpan: 1 },
  ],
  "Thursday": [
    { title: "CSE 0688 2292", room: "Room 630", teacher: "FIF", type: "lab", colSpan: 3 },
    { title: "CSE 0612 2260", room: "Room 303", teacher: "MMH", type: "lab", colSpan: 2 },
    { title: "Lunch Break", type: "break", colSpan: 1 },
    { title: "CSE 0613 2234", room: "Room 304", teacher: "MHM", type: "lab", colSpan: 3 },
  ],
};

function getScheduleForDate(date: Date, section: "A" | "B" = "B"): ScheduleEntry[] {
  const day = date.getDay(); // 0=Sun, 1=Mon, 2=Tue, 3=Wed, 4=Thu, 5=Fri, 6=Sat
  if (day === 5 || day === 6) return []; // BD weekend

  const routine = section === "B" ? SECTION_B_ROUTINE[day] : SECTION_A_ROUTINE[day];
  if (!routine) return [];

  return routine.map(p => ({
    time: p.time,
    endTime: p.endTime,
    course: p.course,
    courseCode: p.courseCode,
    room: p.room,
    teacher: p.teacher,
    type: p.type,
    periods: p.periods,
  }));
}

function formatDate(date: Date): string {
  return date.toLocaleDateString("en-US", {
    weekday: "long",
    year: "numeric",
    month: "long",
    day: "numeric",
  });
}

// ─── SVG ICONS ─────────────────────────────────────────────────────────────────

const IconLeft = () => (
  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
    <polyline points="15 18 9 12 15 6"/>
  </svg>
);

const IconRight = () => (
  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
    <polyline points="9 18 15 12 9 6"/>
  </svg>
);

// ─── 1. LANDING PAGE ──────────────────────────────────────────────────────────

function LandingPage({
  onLogin,
  onSignup,
}: {
  onLogin: () => void;
  onSignup: () => void;
}) {
  return (
    <div
      style={{
        height: "100vh",
        width: "100%",
        display: "flex",
        flexDirection: "column",
        justifyContent: "flex-end",
        backgroundImage: 'linear-gradient(180deg, rgba(17, 17, 17, 0.0) 0%, rgba(17, 17, 17, 0.0) 30%, rgba(17, 17, 17, 0.35) 60%, rgba(17, 17, 17, 0.85) 85%, #111111 100%), url("/batch_photo.jpg")',
        backgroundSize: "cover",
        backgroundPosition: "center top",
        backgroundRepeat: "no-repeat",
        filter: "grayscale(100%)",
        color: "#ffffff",
        overflow: "hidden",
        position: "relative",
      }}
    >
      {/* Bottom Floating Portal Card & Student Credits - No top bar */}
      <main
        style={{
          zIndex: 30,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          padding: "0 20px 28px",
          width: "100%",
        }}
      >
        <div
          style={{
            maxWidth: 620,
            width: "100%",
            textAlign: "center",
            background: "rgba(17, 17, 17, 0.85)",
            border: "1px solid rgba(255, 255, 255, 0.22)",
            borderRadius: 4,
            padding: "26px 32px 24px",
            boxShadow: "none",
          }}
        >
          <div
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 8,
              background: "transparent",
              border: "1px solid rgba(255, 255, 255, 0.45)",
              borderRadius: 4,
              padding: "4px 12px",
              fontSize: 11,
              fontWeight: 500,
              color: "#ffffff",
              marginBottom: 10,
            }}
          >
            <span>Student Academic Portal</span>
          </div>

          <h1
            style={{
              fontSize: "clamp(22px, 3.4vw, 30px)",
              fontWeight: 600,
              color: "#ffffff",
              marginBottom: 8,
              lineHeight: 1.25,
            }}
          >
            Welcome to SUST CSE Student Portal
          </h1>

          <p
            style={{
              fontSize: 14,
              color: "#d4d4d4",
              lineHeight: 1.5,
              maxWidth: 520,
              margin: "0 auto 20px",
              fontWeight: 500,
            }}
          >
            Department of Computer Science &amp; Engineering · Shahjalal University of Science &amp; Technology · Running Batches 21–25
          </p>

          <div style={{ display: "flex", gap: 12, justifyContent: "center", flexWrap: "wrap" }}>
            <button
              id="hero-login-btn"
              onClick={onLogin}
              style={{
                background: "#ffffff",
                color: "#111111",
                border: "1px solid #ffffff",
                borderRadius: 4,
                padding: "12px 34px",
                fontSize: 15,
                fontWeight: 600,
                cursor: "pointer",
                boxShadow: "none",
                transition: "all 0.15s ease",
              }}
            >
              Sign In
            </button>
            <button
              id="hero-signup-btn"
              onClick={onSignup}
              style={{
                background: "transparent",
                color: "#ffffff",
                border: "1px solid rgba(255, 255, 255, 0.38)",
                borderRadius: 4,
                padding: "12px 26px",
                fontSize: 15,
                fontWeight: 600,
                cursor: "pointer",
                transition: "all 0.15s ease",
              }}
            >
              Student Registration
            </button>
          </div>
        </div>

        {/* Clear & Sleek Student Credit */}
        <div
          style={{
            marginTop: 14,
            textAlign: "center",
            background: "rgba(17, 17, 17, 0.75)",
            border: "1px solid rgba(255, 255, 255, 0.14)",
            borderRadius: 4,
            padding: "7px 22px",
          }}
        >
          <span style={{ fontSize: 12, color: "#d4d4d4", fontWeight: 500 }}>
            Academic Project Developed by{" "}
            <span style={{ color: "#ffffff", fontWeight: 600 }}>Afif Zaman Khan (2023331020)</span>
            {" "}&amp;{" "}
            <span style={{ color: "#ffffff", fontWeight: 600 }}>Usama (2023331088)</span>
          </span>
        </div>
      </main>
    </div>
  );
}

function AuthPage({
  mode,
  onSwitch,
  onSuccess,
  onBack,
  presetReg,
  resetLink,
}: {
  mode: "login" | "signup";
  onSwitch: () => void;
  onSuccess: (u: User) => void;
  onBack: () => void;
  presetReg?: string;
  resetLink?: { login: string; code: string } | null; // opened from the reset email
}) {
  // Simple login (Afif): reg no (or email) + password to sign in.
  // Students register with their SUST student email <reg>@student.sust.edu only;
  // the CR of their batch approves them. Teachers register with any email; the
  // developer approves them and gives them courses.
  const [form, setForm] = useState({
    registration: presetReg || "",
    name: "",
    email: "",
    designation: "",
    password: "",
    confirm: "",
  });
  const [who, setWho] = useState<"student" | "teacher">("student");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [loading, setLoading] = useState(false);
  const [showPass, setShowPass] = useState(false);
  const [forgotOpen, setForgotOpen] = useState(Boolean(resetLink));

  // Email code: sent first, the account is created only with the right code.
  const [otpNeeded, setOtpNeeded] = useState(false);
  const [otp, setOtp] = useState("");
  const [emailToken, setEmailToken] = useState("");
  const [codeSentTo, setCodeSentTo] = useState("");

  useEffect(() => {
    let active = true;
    signupOtpEnabled().then(on => {
      if (active) setOtpNeeded(on);
    });
    return () => {
      active = false;
    };
  }, []);

  const set = (k: string) => (e: React.ChangeEvent<HTMLInputElement>) => {
    setForm(f => ({ ...f, [k]: e.target.value }));
    setError("");
  };

  const regTyped = form.registration.trim();
  const email = who === "student"
    ? (REG_PATTERN.test(regTyped) ? `${regTyped}@student.sust.edu` : "")
    : form.email.trim().toLowerCase();
  const codeStep = mode === "signup" && otpNeeded && emailToken !== "" && codeSentTo === email;

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setNotice("");

    // Quick checks for a nicer UX. The Go backend checks all of these again.
    const reg = form.registration.trim();
    if (mode === "login") {
      if (!reg || !form.password) {
        setError("Enter your registration number (or email) and password.");
        return;
      }
    } else {
      if (!form.name.trim() || (who === "student" ? !reg : !email) || !form.password) {
        setError("Please fill in every field.");
        return;
      }
      if (who === "student" && !REG_PATTERN.test(reg)) {
        setError("Registration number must be like 2023331045 (batches 2021–2025).");
        return;
      }
      if (who === "teacher" && email.endsWith("@student.sust.edu")) {
        setError("Teachers should use a personal or official email, not a student.sust.edu address.");
        return;
      }
      if (form.password !== form.confirm) {
        setError("Passwords do not match.");
        return;
      }
      if (otpNeeded && !codeStep) {
        setLoading(true);
        try {
          const res = await sendSignupCodeRequest(email, who === "student" ? reg : "", who);
          setEmailToken(res.data.email_token);
          setCodeSentTo(email);
          setOtp(res.data.dev_otp || "");
          setNotice(`We sent a 6-digit code to ${email}. Check Inbox and Spam.`);
        } catch (err) {
          setError(err instanceof Error ? err.message : "Could not send the code.");
        } finally {
          setLoading(false);
        }
        return;
      }
      if (otpNeeded && !/^\d{6}$/.test(otp.trim())) {
        setError("Enter the 6-digit code from your email.");
        return;
      }
    }

    setLoading(true);
    try {
      if (mode === "login") {
        const authUser = await loginRequest(reg, form.password);
        setForm(f => ({ ...f, password: "", confirm: "" })); // don't keep the password in memory
        onSuccess(toUiUser(authUser));
        return;
      }
      if (who === "teacher") {
        await teacherSignupRequest({
          full_name: form.name.trim(),
          designation: form.designation.trim(),
          email,
          password: form.password,
          confirm_password: form.confirm,
          otp: otpNeeded ? otp.trim() : undefined,
          email_token: otpNeeded ? emailToken : undefined,
        });
        setForm({ registration: email, name: "", email: "", designation: "", password: "", confirm: "" });
        setOtp("");
        setEmailToken("");
        setCodeSentTo("");
        setWho("student");
        onSwitch();
        setNotice("Teacher account created! The developer will approve it and give you your courses. After that, sign in with your email and password.");
        return;
      }
      const res = await signupRequest({
        reg_no: reg,
        full_name: form.name.trim(),
        email,
        password: form.password,
        confirm_password: form.confirm,
        otp: otpNeeded ? otp.trim() : undefined,
        email_token: otpNeeded ? emailToken : undefined,
      });
      if (res.user) {
        onSuccess(toUiUser(res.user));
        return;
      }
      // Pending: back to Sign In with a clear message.
      setForm({ registration: reg, name: "", email: "", designation: "", password: "", confirm: "" });
      setOtp("");
      setEmailToken("");
      setCodeSentTo("");
      onSwitch();
      setNotice("Account created! Your class CR will approve it. After that, sign in with your registration number and password.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong.");
    } finally {
      setLoading(false);
    }
  };

  const tab = (id: "login" | "signup", text: string) => (
    <button
      id={id === "login" ? "auth-tab-signin" : "auth-tab-signup"}
      type="button"
      onClick={() => {
        if (mode !== id) {
          setError("");
          setNotice("");
          setForgotOpen(false);
          onSwitch();
        }
      }}
      style={{
        flex: 1, padding: "10px 14px", borderRadius: 4, fontWeight: 600, fontSize: 14,
        border: "none", cursor: "pointer",
        background: mode === id ? "#ffffff" : "transparent",
        color: mode === id ? "#111111" : "#737373",
        boxShadow: "none",
      }}
    >
      {text}
    </button>
  );

  const buttonText = loading
    ? mode === "login" ? "Signing in…" : codeStep ? "Creating account…" : otpNeeded ? "Sending code…" : "Creating account…"
    : mode === "login" ? "Sign In" : otpNeeded && !codeStep ? "Send Email Code" : "Create Account";

  return (
    <div style={{ minHeight: "100vh", background: "#fafafa", display: "flex", flexDirection: "column" }}>
      <div style={{ padding: "18px 24px" }}>
        <button id="auth-back-btn" onClick={onBack} className="btn btn-ghost" style={{ fontSize: 14, gap: 6, fontWeight: 600 }}>
          <IconLeft /> Back to Home
        </button>
      </div>

      <div style={{ flex: 1, display: "flex", alignItems: "center", justifyContent: "center", padding: "20px" }}>
        <div style={{
          background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
          padding: "32px", width: "100%", maxWidth: 420,
          boxShadow: "none",
        }}>
          <div style={{ textAlign: "center", marginBottom: 20 }}>
            <h2 style={{ fontWeight: 600, fontSize: 22, color: "#111111", marginBottom: 2 }}>SUST CSE Portal</h2>
            <p style={{ color: "#737373", fontSize: 13 }}>
              {forgotOpen ? "Forgot your password?" : mode === "login" ? "Sign in to your account" : who === "teacher" ? "Create your teacher account" : "Create your student account"}
            </p>
          </div>

          {forgotOpen ? (
            <ForgotPassword
              initialLogin={resetLink?.login || form.registration}
              initialCode={resetLink?.code}
              onCancel={() => setForgotOpen(false)}
              onDone={login => {
                setForgotOpen(false);
                setForm(f => ({ ...f, registration: login, password: "" }));
                setNotice("Password changed. Sign in with your new password.");
              }}
            />
          ) : (
            <>
              <div style={{ display: "flex", background: "#f2f2f2", borderRadius: 4, padding: 4, marginBottom: 18 }}>
                {tab("login", "Sign In")}
                {tab("signup", "Register")}
              </div>

              {notice && (
                <div style={{ background: "#fafafa", border: "1px solid #d4d4d4", borderRadius: 4, padding: "10px 12px", fontSize: 13, color: "#111111", fontWeight: 500, marginBottom: 14, lineHeight: 1.5 }}>
                  {notice}
                </div>
              )}
              {error && (
                <div style={{ background: "#f2f2f2", border: "1px solid #d4d4d4", borderRadius: 4, padding: "10px 12px", fontSize: 13, color: "#111111", fontWeight: 500, marginBottom: 14, lineHeight: 1.5 }}>
                  {error.charAt(0).toUpperCase() + error.slice(1)}
                </div>
              )}

              <form onSubmit={submit} style={{ display: "flex", flexDirection: "column", gap: 14 }}>
                {mode === "signup" && (
                  <div style={{ display: "flex", gap: 8 }}>
                    {(["student", "teacher"] as const).map(w => (
                      <button
                        key={w}
                        id={`register-as-${w}`}
                        type="button"
                        onClick={() => { setWho(w); setError(""); setNotice(""); setEmailToken(""); setOtp(""); }}
                        style={{
                          flex: 1, padding: "8px 10px", borderRadius: 4, fontWeight: 600, fontSize: 13, cursor: "pointer",
                          background: who === w ? "#f2f2f2" : "#ffffff", color: who === w ? "#111111" : "#737373",
                          border: `1px solid ${who === w ? "#111111" : "#d4d4d4"}`,
                        }}
                      >
                        {w === "student" ? "I am a student" : "I am a teacher"}
                      </button>
                    ))}
                  </div>
                )}

                {mode === "signup" && (
                  <div>
                    <label className="input-label">Full Name</label>
                    <input id="f-name" className="input-field" placeholder="Your name" value={form.name} onChange={set("name")} />
                  </div>
                )}

                {(mode === "login" || who === "student") && (
                  <div>
                    <label className="input-label">{mode === "login" ? "Registration Number or Email" : "Registration Number"}</label>
                    <input
                      id="f-reg"
                      className="input-field"
                      inputMode={mode === "signup" ? "numeric" : undefined}
                      placeholder={mode === "login" ? "e.g. 2023331045 (teachers: your email)" : "e.g. 2023331045"}
                      value={form.registration}
                      onChange={set("registration")}
                    />
                  </div>
                )}

                {mode === "signup" && who === "student" && (
                  <div>
                    <label className="input-label">Email</label>
                    <div id="f-student-email" style={{
                      padding: "11px 14px", borderRadius: 4, border: "1px solid #e5e5e5", background: "#fafafa",
                      fontSize: 14, fontWeight: 600, color: email ? "#111111" : "#a3a3a3", wordBreak: "break-all",
                    }}>
                      {email || "<registration number>@student.sust.edu"}
                    </div>
                    <span style={{ fontSize: 12, color: "#737373", marginTop: 4, display: "block" }}>
                      Students use only their SUST student email. Codes and reset links go here.
                    </span>
                  </div>
                )}

                {mode === "signup" && who === "teacher" && (
                  <>
                    <div>
                      <label className="input-label">Designation</label>
                      <input id="f-designation" className="input-field" placeholder="e.g. Lecturer, Assistant Professor" value={form.designation} onChange={set("designation")} />
                    </div>
                    <div>
                      <label className="input-label">Email</label>
                      <input id="f-email" className="input-field" type="email" placeholder="you@gmail.com or you@sust.edu" value={form.email} onChange={set("email")} />
                      <span style={{ fontSize: 12, color: "#737373", marginTop: 4, display: "block" }}>
                        Any email you use. You sign in with it; reset links are sent here.
                      </span>
                    </div>
                  </>
                )}

                <div>
                  <label className="input-label">Password</label>
                  <div style={{ position: "relative" }}>
                    <input
                      id="f-pass"
                      className="input-field"
                      type={showPass ? "text" : "password"}
                      placeholder="Password"
                      value={form.password}
                      onChange={set("password")}
                      style={{ paddingRight: 56 }}
                    />
                    <button
                      type="button"
                      onClick={() => setShowPass(v => !v)}
                      style={{
                        position: "absolute", right: 12, top: "50%", transform: "translateY(-50%)",
                        background: "none", border: "none", cursor: "pointer", color: "#525252",
                        fontSize: 12, fontWeight: 600,
                      }}
                    >
                      {showPass ? "HIDE" : "SHOW"}
                    </button>
                  </div>
                  {mode === "signup" && (
                    <span style={{ fontSize: 12, color: "#737373", marginTop: 4, display: "block" }}>
                      At least 8 characters, with a letter and a digit.
                    </span>
                  )}
                </div>

                {mode === "signup" && (
                  <div>
                    <label className="input-label">Confirm Password</label>
                    <input id="f-confirm" className="input-field" type="password" placeholder="Repeat password" value={form.confirm} onChange={set("confirm")} />
                  </div>
                )}

                {codeStep && (
                  <div>
                    <label className="input-label">Email Code</label>
                    <input
                      id="f-otp"
                      className="input-field"
                      inputMode="numeric"
                      maxLength={6}
                      placeholder="6-digit code"
                      value={otp}
                      onChange={e => { setOtp(e.target.value.replace(/\D/g, "")); setError(""); }}
                      style={{ fontWeight: 600 }}
                    />
                    <button
                      type="button"
                      onClick={() => { setEmailToken(""); setOtp(""); setNotice(""); }}
                      style={{ background: "none", border: "none", padding: 0, marginTop: 6, cursor: "pointer", color: "#111111", fontSize: 13, fontWeight: 600 }}
                    >
                      Didn&apos;t get it? Send a new code
                    </button>
                  </div>
                )}

                <button id="auth-submit-btn" type="submit" disabled={loading} className="btn btn-primary btn-lg" style={{ width: "100%", marginTop: 4 }}>
                  {buttonText}
                </button>

                {mode === "login" && (
                  <button
                    id="forgot-password-link"
                    type="button"
                    onClick={() => { setError(""); setNotice(""); setForgotOpen(true); }}
                    style={{ background: "none", border: "none", padding: 0, cursor: "pointer", color: "#111111", fontSize: 14, fontWeight: 600 }}
                  >
                    Forgot password?
                  </button>
                )}
              </form>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

// ─── 3. SEMESTER SELECTION PAGE (AFTER LOGIN) ──────────────────────────────────

function SemesterSelectPage({
  user,
  onSelectSemester,
  onOpenProfile,
  onLogout,
}: {
  user: User;
  onSelectSemester: (semNumber: number) => void;
  onOpenProfile: () => void;
  onLogout: () => void;
}) {
  const th: React.CSSProperties = { textAlign: "left", padding: "10px 12px", fontSize: 13, color: "#737373", fontWeight: 500 };
  const td: React.CSSProperties = { padding: "12px", fontSize: 14, color: "#111111", borderTop: "1px solid #e5e5e5" };
  return (
    <div style={{ minHeight: "100vh", background: "#fafafa" }}>
      <header style={{
        background: "#ffffff", borderBottom: "1px solid #d4d4d4", padding: "0 24px", height: 56,
        display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12,
      }}>
        <div style={{ fontWeight: 500, fontSize: 15, color: "#111111" }}>SUST CSE Portal</div>
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <button id="sem-profile-btn" onClick={onOpenProfile} className="btn btn-secondary" style={{ padding: "6px 12px", fontSize: 13 }}>
            Profile
          </button>
          <button id="sem-logout-btn" onClick={onLogout} className="btn btn-secondary" style={{ padding: "6px 12px", fontSize: 13 }}>
            Log Out
          </button>
        </div>
      </header>

      <main style={{ maxWidth: 760, margin: "0 auto", padding: "32px 20px" }}>
        <h1 style={{ fontSize: 22, fontWeight: 500, color: "#111111", marginBottom: 4 }}>{user.name}</h1>
        <p style={{ fontSize: 14, color: "#525252", marginBottom: 28 }}>
          {user.registration} · {user.batchLabel} ({user.session}) · Section {user.section} · CGPA {user.cgpa ?? "—"}
        </p>

        <h2 style={{ fontSize: 16, fontWeight: 500, color: "#111111", marginBottom: 10 }}>Semesters</h2>
        <div style={{ background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, overflowX: "auto" }}>
          <table style={{ width: "100%", borderCollapse: "collapse" }}>
            <thead>
              <tr><th style={th}>Semester</th><th style={th}>Courses</th><th style={th}>Credits</th><th style={th}>GPA</th><th style={th}></th></tr>
            </thead>
            <tbody>
              {ALL_SEMESTERS.map(sem => {
                const isCurrent = sem.status === "current";
                return (
                  <tr key={sem.number} id={`semester-card-${sem.number}`}>
                    <td style={td}>
                      {sem.term}
                      {isCurrent && <span style={{ color: "#737373" }}> · running</span>}
                    </td>
                    <td style={td}>{sem.courseCount}</td>
                    <td style={td}>{sem.credits}</td>
                    <td style={td}>{isCurrent ? "—" : sem.gpa.toFixed(2)}</td>
                    <td style={{ ...td, textAlign: "right" }}>
                      <button
                        className={`btn ${isCurrent ? "btn-primary" : "btn-secondary"}`}
                        style={{ padding: "6px 14px", fontSize: 13 }}
                        onClick={() => onSelectSemester(sem.number)}
                      >
                        Open
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </main>
    </div>
  );
}

// ─── 4. DASHBOARD (VIEWING SPECIFIC SEMESTER) ──────────────────────────────────

function Dashboard({
  user,
  selectedSemester,
  initialTab,
  onUpdateUser,
  onChangeSemester,
  onLogout,
}: {
  user: User;
  selectedSemester: number;
  initialTab?: DashTab;
  onUpdateUser: (u: User) => void;
  onChangeSemester: () => void;
  onLogout: () => void;
}) {
  const is4thSem = selectedSemester === 4;
  const [tab, setTab] = useState<DashTab>(() => {
    const saved = readNav<DashTab>(TAB_KEY);
    return initialTab || (saved && (saved !== "schedule" || is4thSem) ? saved : is4thSem ? "schedule" : "courses");
  });
  useEffect(() => saveNav(TAB_KEY, tab), [tab]);

  // Student Profile Editing & Batch 21-25 Directory State
  const [editingProfile, setEditingProfile] = useState(false);
  const [profileForm, setProfileForm] = useState({
    full_name: user.name,
    phone: user.phone || "",
    hall_name: user.hallName || "Shah Paran Hall",
  });
  const [profileSaving, setProfileSaving] = useState(false);
  const [profileMsg, setProfileMsg] = useState("");
  const [directory, setDirectory] = useState<AuthUser[]>([]);
  const [batchFilter, setBatchFilter] = useState<string>("");

  // When the saved profile changes, refill the form. Done during render
  // (React's recommended pattern) instead of in an effect, to avoid an extra render.
  const profileKey = `${user.name}|${user.phone ?? ""}|${user.hallName ?? ""}`;
  const [seenProfileKey, setSeenProfileKey] = useState(profileKey);
  if (profileKey !== seenProfileKey) {
    setSeenProfileKey(profileKey);
    setProfileForm({
      full_name: user.name,
      phone: user.phone || "",
      hall_name: user.hallName || "Shah Paran Hall",
    });
  }

  useEffect(() => {
    if (tab !== "profile") return;
    let active = true;
    fetchStudentsDirectory(batchFilter || undefined).then(list => {
      if (active) setDirectory(list);
    });
    return () => {
      active = false;
    };
  }, [tab, batchFilter, user.name]);

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    setProfileSaving(true);
    setProfileMsg("");
    try {
      const updatedAuth = await updateProfileRequest(profileForm);
      onUpdateUser(toUiUser(updatedAuth));
      setEditingProfile(false);
      setProfileMsg("Profile saved securely on Go backend!");
    } catch (err) {
      setProfileMsg(err instanceof Error ? err.message : "Could not update profile.");
    } finally {
      setProfileSaving(false);
    }
  };

  const [selectedDate, setSelectedDate] = useState(new Date());
  const [calOffset, setCalOffset] = useState(0);

  // Student Section Auto-Detection:
  // Even registration last digits -> Section B
  // Odd registration last digits -> Section A
  const autoSection = getSectionByReg(user.registration);
  const [section, setSection] = useState<"A" | "B">(autoSection);

  // Day 2: Live Go Backend API States
  const [liveCurrent, setLiveCurrent] = useState<LiveCurrentClass | null>(null);
  const [liveAttendance, setLiveAttendance] = useState<LiveAttendanceProfile | null>(null);
  const [checkRoomName, setCheckRoomName] = useState<string>("Room 303");
  const [roomResult, setRoomResult] = useState<LiveRoomConflict | null>(null);
  const [isCheckingRoom, setIsCheckingRoom] = useState<boolean>(false);

  // Day 3: Course Syllabus & Lab Assignment Modal State
  const [inspectCourseCode, setInspectCourseCode] = useState<string | null>(null);
  const [courseDetailData, setCourseDetailData] = useState<CourseDetailResponse | null>(null);
  const [loadingCourseDetail, setLoadingCourseDetail] = useState<boolean>(false);
  const [assignmentSubmitting, setAssignmentSubmitting] = useState<string | null>(null);
  const [submitSuccess, setSubmitSuccess] = useState<string | null>(null);

  const handleOpenCourseModal = async (code: string) => {
    setInspectCourseCode(code);
    setLoadingCourseDetail(true);
    setSubmitSuccess(null);
    const data = await fetchCourseDetails(code);
    setCourseDetailData(data);
    setLoadingCourseDetail(false);
  };

  const handleSubmitLabAssignment = async (asgId: string) => {
    setAssignmentSubmitting(asgId);
    const ok = await submitLabAssignment(asgId, "Lab_Submission_SourceCode.zip");
    if (ok) {
      setSubmitSuccess(asgId);
    }
    setAssignmentSubmitting(null);
  };

  useEffect(() => {
    let isMounted = true;
    async function loadLiveData() {
      const isHealthy = await checkBackendHealth();
      if (isHealthy) {
        const cur = await fetchLiveCurrentClass(section);
        if (isMounted && cur) setLiveCurrent(cur);
        const att = await fetchLiveAttendance();
        if (isMounted && att) setLiveAttendance(att);
      }
    }
    loadLiveData();
    const interval = setInterval(loadLiveData, 20000); // 20s auto refresh
    return () => {
      isMounted = false;
      clearInterval(interval);
    };
  }, [section, user.registration]);

  const handleCheckRoom = async () => {
    setIsCheckingRoom(true);
    const day = selectedDate.getDay() >= 0 && selectedDate.getDay() <= 4 ? selectedDate.getDay() : 0;
    const nowMin = new Date().getHours() * 60 + new Date().getMinutes();
    const res = await fetchRoomConflict(day, nowMin, nowMin + 45, checkRoomName);
    setRoomResult(res);
    setIsCheckingRoom(false);
  };
  const [scheduleMode, setScheduleMode] = useState<"daily" | "weekly">("daily");

  const today = new Date();
  const calBase = new Date(today.getFullYear(), today.getMonth() + calOffset, 1);
  const schedule = getScheduleForDate(selectedDate, section);
  const isWeekend = selectedDate.getDay() === 5 || selectedDate.getDay() === 6;

  const currentSemInfo = ALL_SEMESTERS.find(s => s.number === selectedSemester) || ALL_SEMESTERS[3];

  const firstDay = calBase.getDay();
  const daysInMonth = new Date(calBase.getFullYear(), calBase.getMonth() + 1, 0).getDate();
  const calCells: (number | null)[] = [
    ...Array(firstDay).fill(null),
    ...Array.from({ length: daysInMonth }, (_, i) => i + 1),
  ];
  while (calCells.length % 7 !== 0) calCells.push(null);

  const isToday = (d: number | null) => {
    if (!d) return false;
    return new Date(calBase.getFullYear(), calBase.getMonth(), d).toDateString() === today.toDateString();
  };
  const isSelected = (d: number | null) => {
    if (!d) return false;
    return new Date(calBase.getFullYear(), calBase.getMonth(), d).toDateString() === selectedDate.toDateString();
  };
  const hasClass = (d: number | null) => {
    if (!d) return false;
    return getScheduleForDate(new Date(calBase.getFullYear(), calBase.getMonth(), d), section).length > 0;
  };
  const selectDay = (d: number | null) => {
    if (!d) return;
    setSelectedDate(new Date(calBase.getFullYear(), calBase.getMonth(), d));
  };

  const navItems: { id: DashTab; label: string }[] = [
    ...(is4thSem ? [{ id: "schedule" as DashTab, label: "Schedule" }] : []),
    { id: "courses", label: "Courses" },
    { id: "transcript", label: "Results" },
    { id: "classroom", label: "My Class" },
    { id: "notices", label: "Notices" },
    { id: "crpanel", label: "Labs & Chat" },
    { id: "election", label: "CR Election" },
    { id: "profile", label: "Profile" },
    { id: "settings", label: "Password" },
  ];

  const activeWeeklyGrid = section === "B" ? WEEKLY_GRID_B : WEEKLY_GRID_A;
  const daysOrder = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"];
  const currentDayName = BD_DAY_NAMES[today.getDay()];

  return (
    <div style={{ minHeight: "100vh", background: "#fafafa", display: "flex", flexDirection: "column" }}>
      <header className="dash-header" style={{
        background: "#ffffff", borderBottom: "1px solid #d4d4d4", padding: "0 24px",
        display: "flex", alignItems: "center", justifyContent: "space-between", height: 56, gap: 12,
      }}>
        <div>
          <div style={{ fontWeight: 500, fontSize: 15, color: "#111111" }}>SUST CSE Portal</div>
          <div style={{ fontSize: 12, color: "#737373" }}>{user.batchLabel} · {currentSemInfo.term}</div>
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <span className="hide-mobile" style={{ fontSize: 13, color: "#525252", marginRight: 4 }}>{user.name} ({user.registration})</span>
          <button onClick={onChangeSemester} className="btn btn-secondary" style={{ padding: "6px 12px", fontSize: 13 }}>
            Semesters
          </button>
          <button id="dash-logout-btn" onClick={onLogout} className="btn btn-secondary" style={{ padding: "6px 12px", fontSize: 13 }}>
            Log Out
          </button>
        </div>
      </header>

      {/* Main Layout */}
      <div className="dash-body" style={{ display: "flex", flex: 1 }}>
        {/* Sidebar Nav */}
        <aside className="dash-aside" style={{
          width: 240, background: "#ffffff", borderRight: "1px solid #d4d4d4",
          padding: "20px 14px", display: "flex", flexDirection: "column", gap: 6
        }}>
          {navItems.map(item => (
            <button
              key={item.id}
              onClick={() => setTab(item.id)}
              style={{
                display: "flex", alignItems: "center", gap: 10, padding: "10px 14px",
                borderRadius: 4, border: "none", cursor: "pointer", fontSize: 14, fontWeight: 600,
                textAlign: "left", width: "100%", transition: "all 0.15s ease",
                background: tab === item.id ? "#111111" : "transparent",
                color: tab === item.id ? "#ffffff" : "#525252",
                boxShadow: "none"
              }}
            >
              <span>{item.label}</span>
            </button>
          ))}

        </aside>

        {/* Content Area */}
        <main className="dash-main" style={{ flex: 1, padding: "24px 32px", overflowY: "auto", minWidth: 0 }}>
          {/* TAB 1: SCHEDULE (DAILY + WEEKLY) */}
          {tab === "schedule" && is4thSem && (
            <div>
              {/* Day 2: Real-Time Live Class Monitor Banner (Go Backend) */}
              {liveCurrent && (
                <div style={{
                  background: liveCurrent.status === "in_class" 
                    ? "#111111" 
                    : "#111111",
                  color: "#ffffff", borderRadius: 4, padding: "14px 20px", marginBottom: 16,
                  display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 12,
                  boxShadow: "none", border: "1px solid rgba(255, 255, 255,0.1)"
                }}>
                  <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
                    <div style={{
                      width: 10, height: 10, borderRadius: "50%",
                      background: liveCurrent.status === "in_class" ? "#111111" : "#e5e5e5",
                      boxShadow: "none"
                    }} />
                    <div>
                                            <div style={{ fontSize: 15, fontWeight: 600, marginTop: 1 }}>
                        {liveCurrent.status === "in_class" && liveCurrent.currentClass ? (
                          `Now in session: ${liveCurrent.currentClass.courseCode} — ${liveCurrent.currentClass.course}`
                        ) : liveCurrent.status === "between_classes" && liveCurrent.nextClass ? (
                          `Next upcoming: ${liveCurrent.nextClass.courseCode} (${liveCurrent.nextClass.time}) in ${liveCurrent.nextClass.room}`
                        ) : liveCurrent.status === "break" ? (
                          "Lunch & Prayer Recess (12:45 PM – 01:45 PM)"
                        ) : liveCurrent.status === "weekend" ? (
                          "Weekend (Friday/Saturday) — Department Closed"
                        ) : (
                          "Classes concluded for today"
                        )}
                      </div>
                    </div>
                  </div>
                  {liveCurrent.currentClass && (
                    <div style={{ display: "flex", gap: 8 }}>
                      <span style={{ background: "rgba(255, 255, 255,0.18)", padding: "4px 10px", borderRadius: 4, fontSize: 12, fontWeight: 600 }}>
                        {liveCurrent.currentClass.room}
                      </span>
                      <span style={{ background: "rgba(255, 255, 255,0.18)", padding: "4px 10px", borderRadius: 4, fontSize: 12, fontWeight: 600 }}>
                        {liveCurrent.currentClass.teacher}
                      </span>
                    </div>
                  )}
                </div>
              )}
              {/* Section Selector & View Switcher Bar */}
              <div style={{
                background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                padding: "16px 20px", marginBottom: 18, boxShadow: "none",
                display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 14
              }}>
                {/* Section Toggle */}
                <div style={{ display: "flex", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
                  <span style={{ fontSize: 13, fontWeight: 600, color: "#525252" }}>
                    Section
                  </span>
                  <div style={{ display: "inline-flex", background: "#f2f2f2", padding: 3, borderRadius: 4, border: "1px solid #d4d4d4" }}>
                    <button
                      id="sec-b-btn"
                      onClick={() => setSection("B")}
                      style={{
                        padding: "7px 18px", borderRadius: 4, fontSize: 13, fontWeight: 600,
                        border: "none", cursor: "pointer", transition: "all 0.15s ease",
                        background: section === "B" ? "#111111" : "transparent",
                        color: section === "B" ? "#ffffff" : "#525252",
                        boxShadow: "none"
                      }}
                    >
                      B (even roll){autoSection === "B" ? " · yours" : ""}
                    </button>
                    <button
                      id="sec-a-btn"
                      onClick={() => setSection("A")}
                      style={{
                        padding: "7px 18px", borderRadius: 4, fontSize: 13, fontWeight: 600,
                        border: "none", cursor: "pointer", transition: "all 0.15s ease",
                        background: section === "A" ? "#111111" : "transparent",
                        color: section === "A" ? "#ffffff" : "#525252",
                        boxShadow: "none"
                      }}
                    >
                      A (odd roll){autoSection === "A" ? " · yours" : ""}
                    </button>
                  </div>
                </div>

                {/* Mode Switcher: Daily Timeline vs Full Weekly Routine */}
                <div style={{ display: "inline-flex", background: "#f2f2f2", padding: 3, borderRadius: 4, border: "1px solid #d4d4d4" }}>
                  <button
                    onClick={() => setScheduleMode("daily")}
                    style={{
                      padding: "7px 16px", borderRadius: 4, fontSize: 13, fontWeight: 600,
                      border: "none", cursor: "pointer", transition: "all 0.15s ease",
                      background: scheduleMode === "daily" ? "#404040" : "transparent",
                      color: scheduleMode === "daily" ? "#ffffff" : "#525252",
                    }}
                  >
                    Day
                  </button>
                  <button
                    onClick={() => setScheduleMode("weekly")}
                    style={{
                      padding: "7px 16px", borderRadius: 4, fontSize: 13, fontWeight: 600,
                      border: "none", cursor: "pointer", transition: "all 0.15s ease",
                      background: scheduleMode === "weekly" ? "#404040" : "transparent",
                      color: scheduleMode === "weekly" ? "#ffffff" : "#525252",
                    }}
                  >
                    Week
                  </button>
                </div>
              </div>

              {/* MODE 1: DAILY TIMELINE */}
              {scheduleMode === "daily" ? (
                <div className="stack-mobile" style={{ display: "grid", gridTemplateColumns: "1fr 290px", gap: 18 }}>
                  {/* Daily Class Slots */}
                  <div>
                    {/* Header card */}
                    <div style={{
                      background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                      padding: "16px 20px", marginBottom: 14, boxShadow: "none",
                      display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10
                    }}>
                      <div>
                        <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 2 }}>
                                                    <h2 style={{ fontWeight: 600, fontSize: 18, color: "#111111" }}>
                            Classes — Section {section}
                          </h2>
                        </div>
                        <p style={{ color: "#404040", fontSize: 13, fontWeight: 500 }}>{formatDate(selectedDate)}</p>
                      </div>

                      <div style={{ display: "flex", gap: 6 }}>
                        <button
                          id="day-prev"
                          onClick={() => {
                            const d = new Date(selectedDate);
                            d.setDate(d.getDate() - 1);
                            setSelectedDate(d);
                          }}
                          className="btn btn-secondary"
                          style={{ padding: "6px 12px", fontSize: 13 }}
                        >
                          <IconLeft /> Prev
                        </button>
                        <button
                          id="day-today"
                          onClick={() => setSelectedDate(new Date())}
                          className="btn btn-primary"
                          style={{ padding: "6px 14px", fontSize: 13 }}
                        >
                          Today
                        </button>
                        <button
                          id="day-next"
                          onClick={() => {
                            const d = new Date(selectedDate);
                            d.setDate(d.getDate() + 1);
                            setSelectedDate(d);
                          }}
                          className="btn btn-secondary"
                          style={{ padding: "6px 12px", fontSize: 13 }}
                        >
                          Next <IconRight />
                        </button>
                      </div>
                    </div>

                    {/* Day's Classes List */}
                    {isWeekend ? (
                      <div style={{
                        background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                        padding: "48px 24px", textAlign: "center", color: "#737373"
                      }}>
                        <div style={{ fontWeight: 600, fontSize: 18, color: "#404040", marginBottom: 4 }}>
                          Weekend Recess (Friday &amp; Saturday)
                        </div>
                        <div style={{ fontSize: 14 }}>No academic classes scheduled on this day.</div>
                      </div>
                    ) : schedule.length === 0 ? (
                      <div style={{
                        background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                        padding: "48px 24px", textAlign: "center", color: "#737373"
                      }}>
                        <div style={{ fontSize: 36, marginBottom: 8 }}></div>
                        <div style={{ fontWeight: 600, fontSize: 18, color: "#404040", marginBottom: 4 }}>
                          No classes
                        </div>
                        <div style={{ fontSize: 14 }}>
                          There are no classes scheduled for Section {section} on {BD_DAY_NAMES[selectedDate.getDay()]}.
                        </div>
                      </div>
                    ) : (
                      <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
                        {schedule.map((s, i) => (
                          <div key={i} style={{
                            background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                            padding: "12px 16px", display: "flex", gap: 16, alignItems: "baseline", flexWrap: "wrap",
                          }}>
                            <div style={{ width: 150, fontSize: 13, color: "#525252" }}>{s.time} – {s.endTime}</div>
                            <div style={{ flex: 1, minWidth: 220 }}>
                              <div style={{ fontWeight: 500, fontSize: 15, color: "#111111" }}>{s.course}</div>
                              <div style={{ fontSize: 13, color: "#737373", marginTop: 2 }}>
                                {s.courseCode} · {s.type === "lab" ? "Lab" : "Theory"} · {s.room} · {s.teacher}
                              </div>
                            </div>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>

                  {/* Calendar Widget */}
                  <div>
                    <div style={{
                      background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                      padding: 16, boxShadow: "none"
                    }}>
                      {/* Month navigation */}
                      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 12 }}>
                        <span style={{ fontWeight: 600, fontSize: 14, color: "#111111" }}>
                          {calBase.toLocaleDateString("en-US", { month: "long", year: "numeric" })}
                        </span>
                        <div style={{ display: "flex", gap: 4 }}>
                          <button
                            onClick={() => setCalOffset(c => c - 1)}
                            className="btn btn-secondary"
                            style={{ padding: "4px 8px", fontSize: 12 }}
                          >
                            <IconLeft />
                          </button>
                          <button
                            onClick={() => setCalOffset(c => c + 1)}
                            className="btn btn-secondary"
                            style={{ padding: "4px 8px", fontSize: 12 }}
                          >
                            <IconRight />
                          </button>
                        </div>
                      </div>

                      {/* Weekday headers */}
                      <div style={{ display: "grid", gridTemplateColumns: "repeat(7, 1fr)", gap: 2, marginBottom: 4, textAlign: "center" }}>
                        {BD_DAY_NAMES_SHORT.map((day, i) => (
                          <div key={i} style={{ fontSize: 11, fontWeight: 600, color: i === 5 || i === 6 ? "#111111" : "#737373", padding: "4px 0" }}>
                            {day}
                          </div>
                        ))}
                      </div>

                      {/* Day cells */}
                      <div style={{ display: "grid", gridTemplateColumns: "repeat(7, 1fr)", gap: 2 }}>
                        {calCells.map((d, i) => {
                          const todayCell = isToday(d);
                          const sel = isSelected(d);
                          const hc = hasClass(d);
                          const isWk = d ? (new Date(calBase.getFullYear(), calBase.getMonth(), d).getDay() === 5 || new Date(calBase.getFullYear(), calBase.getMonth(), d).getDay() === 6) : false;

                          return (
                            <button
                              key={i}
                              disabled={!d}
                              onClick={() => selectDay(d)}
                              style={{
                                height: 34,
                                border: sel ? "1px solid #111111" : "1px solid transparent",
                                borderRadius: 4,
                                background: sel ? "#f2f2f2" : todayCell ? "#f2f2f2" : "transparent",
                                color: !d ? "transparent" : isWk ? "#a3a3a3" : "#111111",
                                fontWeight: sel || todayCell ? 800 : 600,
                                fontSize: 12,
                                cursor: d ? "pointer" : "default",
                                position: "relative",
                                display: "flex",
                                flexDirection: "column",
                                alignItems: "center",
                                justifyContent: "center"
                              }}
                            >
                              {d}
                              {hc && !sel && (
                                <span style={{
                                  width: 4, height: 4, borderRadius: "50%", background: "#111111",
                                  position: "absolute", bottom: 3
                                }} />
                              )}
                            </button>
                          );
                        })}
                      </div>

                      {/* Legend */}
                      <div style={{ borderTop: "1px solid #e5e5e5", marginTop: 12, paddingTop: 10, display: "flex", justifyContent: "space-between", fontSize: 11, color: "#737373", fontWeight: 600 }}>
                        <span style={{ display: "inline-flex", alignItems: "center", gap: 4 }}>
                          <span style={{ width: 6, height: 6, borderRadius: "50%", background: "#111111" }} />
                          Class Day
                        </span>
                        <span style={{ color: "#111111" }}>Fri/Sat: Weekend</span>
                      </div>
                    </div>

                    {/* Day 2: Live Room Vacancy Checker Widget (Go API) */}
                    <div style={{
                      background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                      padding: "16px 18px", marginBottom: 14, boxShadow: "none"
                    }}>
                      <div style={{ fontSize: 11, fontWeight: 600, color: "#737373", marginBottom: 6 }}>
                        Is a room free now?
                      </div>
                      
                      <div style={{ display: "flex", gap: 6, marginBottom: 10 }}>
                        <select
                          value={checkRoomName}
                          onChange={(e) => setCheckRoomName(e.target.value)}
                          style={{
                            flex: 1, padding: "7px 10px", borderRadius: 4, border: "1px solid #d4d4d4",
                            fontSize: 13, fontWeight: 600, background: "#fafafa", color: "#111111"
                          }}
                        >
                          <option value="Room 303">Room 303 (OOP Lab)</option>
                          <option value="Room 304">Room 304 (DBMS Lab)</option>
                          <option value="Room 629">Room 629 (Theory)</option>
                          <option value="Room 630">Room 630 (DSA Lab)</option>
                          <option value="Gallery 2">Gallery 2 (Theory)</option>
                          <option value="Room EEE">Room EEE (Circuit Lab)</option>
                        </select>
                        <button
                          onClick={handleCheckRoom}
                          disabled={isCheckingRoom}
                          style={{
                            background: "#111111", color: "#ffffff", border: "none",
                            borderRadius: 4, padding: "7px 14px", fontSize: 13, fontWeight: 600,
                            cursor: "pointer", transition: "all 0.15s ease"
                          }}
                        >
                          {isCheckingRoom ? "..." : "Check"}
                        </button>
                      </div>

                      {roomResult && (
                        <div style={{
                          padding: "10px 12px", borderRadius: 4, fontSize: 12, fontWeight: 500,
                          background: roomResult.hasConflict ? "#f2f2f2" : "#fafafa",
                          border: `1px solid ${roomResult.hasConflict ? "#111111" : "#d4d4d4"}`,
                          color: "#111111"
                        }}>
                          <div style={{ fontWeight: 600, marginBottom: 2 }}>
                            {roomResult.hasConflict ? "Occupied Right Now" : "Vacant & Free to Use"}
                          </div>
                          <div>{roomResult.message}</div>
                        </div>
                      )}
                    </div>

                    {/* Day 2: Attendance & Safe-Bunks Summary Card (Go API) */}
                    {liveAttendance && (
                      <div style={{
                        background: "#fafafa",
                        border: "1px solid #d4d4d4", borderRadius: 4,
                        padding: "16px 18px", boxShadow: "none"
                      }}>
                        <div style={{ fontSize: 11, fontWeight: 600, color: "#737373", marginBottom: 6 }}>
                          Attendance
                        </div>
                        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", marginBottom: 8 }}>
                          <span style={{ fontSize: 22, fontWeight: 600, color: "#111111" }}>
                            {liveAttendance.overallPercentage}%
                          </span>
                          <span style={{
                            background: "#f2f2f2", color: "#111111", border: "1px solid #d4d4d4",
                            padding: "3px 8px", borderRadius: 4, fontSize: 11, fontWeight: 600
                          }}>
                            {liveAttendance.overallStatus}
                          </span>
                        </div>
                        <p style={{ fontSize: 12, color: "#525252", lineHeight: 1.4, margin: 0 }}>
                          According to SUST 75% examination rules, you have good standing across all 10 courses with safe bunk buffers.
                        </p>
                      </div>
                    )}
                  </div>
                </div>
              ) : (
                /* MODE 2: OFFICIAL WEEKLY ROUTINE GRID (Matching Official Table) */
                <div style={{
                  background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                  padding: 22, boxShadow: "none", overflowX: "auto"
                }}>
                  <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 14 }}>
                    <div>
                      <h3 style={{ fontWeight: 600, fontSize: 18, color: "#111111" }}>
                        Official Routine Grid — 2/2 (Session 2023–24) · Section {section}
                      </h3>
                      <p style={{ fontSize: 13, color: "#737373", fontWeight: 500 }}>
                        Shahjalal University of Science &amp; Technology · Dept. of Computer Science &amp; Engineering
                      </p>
                    </div>
                    <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
                      <span style={{ display: "inline-flex", alignItems: "center", gap: 6, fontSize: 12, fontWeight: 600, color: "#111111" }}>
                        <span style={{ width: 12, height: 12, borderRadius: 4, background: "#f2f2f2", border: "1px solid #d4d4d4" }} /> Lab Sessional
                      </span>
                      <span style={{ display: "inline-flex", alignItems: "center", gap: 6, fontSize: 12, fontWeight: 600, color: "#111111" }}>
                        <span style={{ width: 12, height: 12, borderRadius: 4, background: "#f2f2f2", border: "1px solid #111111" }} /> Theory Lecture
                      </span>
                      <span style={{ display: "inline-flex", alignItems: "center", gap: 6, fontSize: 12, fontWeight: 600, color: "#525252" }}>
                        <span style={{ width: 12, height: 12, borderRadius: 4, background: "#f2f2f2", border: "1px solid #d4d4d4" }} /> Recess / Lunch
                      </span>
                    </div>
                  </div>

                  {/* Routine Table */}
                  <table style={{ width: "100%", borderCollapse: "collapse", textAlign: "center", fontSize: 12 }}>
                    <thead>
                      <tr style={{ background: "#fafafa", borderBottom: "1px solid #d4d4d4" }}>
                        <th style={{ padding: "10px 8px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111", width: 90 }}>
                          Day
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          9:00 - 9:45 AM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          9:45 - 10:30 AM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          10:30 - 11:15 AM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          11:15 - 12:00 PM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          12:00 - 12:45 PM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, background: "#e5e5e5", color: "#525252", width: 85 }}>
                          12:45 - 1:45 PM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          1:45 - 2:30 PM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          2:30 - 3:15 PM
                        </th>
                        <th style={{ padding: "10px 4px", border: "1px solid #d4d4d4", fontWeight: 600, color: "#111111" }}>
                          3:15 - 4:00 PM
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {daysOrder.map((dayName) => {
                        const isCurrentDay = currentDayName === dayName;
                        const cells = activeWeeklyGrid[dayName] || [];

                        return (
                          <tr key={dayName} style={{ background: isCurrentDay ? "#fafafa" : "#ffffff" }}>
                            <td style={{
                              padding: "14px 8px", border: "1px solid #d4d4d4", fontWeight: 600,
                              color: "#111111", background: isCurrentDay ? "#f2f2f2" : "#fafafa"
                            }}>
                              {dayName}
                              {isCurrentDay && <div style={{ fontSize: 10, color: "#111111", fontWeight: 600 }}>Today</div>}
                            </td>

                            {cells.map((cell, cIdx) => {
                              if (cell.type === "break") {
                                return (
                                  <td
                                    key={cIdx}
                                    colSpan={cell.colSpan}
                                    style={{
                                      padding: "10px 4px", border: "1px solid #d4d4d4",
                                      background: "#f2f2f2", color: "#737373", fontWeight: 600, fontSize: 11
                                    }}
                                  >
                                    Recess / Lunch
                                  </td>
                                );
                              }

                              if (cell.type === "empty") {
                                return (
                                  <td
                                    key={cIdx}
                                    colSpan={cell.colSpan}
                                    style={{
                                      padding: "10px 4px", border: "1px solid #d4d4d4",
                                      background: "#ffffff", color: "#d4d4d4", fontWeight: 500
                                    }}
                                  >
                                    —
                                  </td>
                                );
                              }

                              const isLab = cell.type === "lab";

                              return (
                                <td
                                  key={cIdx}
                                  colSpan={cell.colSpan}
                                  style={{
                                    padding: "10px 6px",
                                    border: "1px solid #d4d4d4",
                                    background: isLab ? "#fafafa" : "#f2f2f2",
                                    color: "#111111",
                                  }}
                                >
                                  <div style={{ fontWeight: 600, fontSize: 12, marginBottom: 2 }}>
                                    {cell.title}
                                  </div>
                                  <div style={{ fontSize: 11, fontWeight: 600, color: "#111111" }}>
                                    {cell.room}
                                  </div>
                                  <div style={{ fontSize: 11, fontWeight: 600, color: "#525252" }}>
                                    {cell.teacher}
                                  </div>
                                </td>
                              );
                            })}
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          )}

          {/* TAB 2: COURSES */}
          {tab === "courses" && (
            <div>
              <h2 style={{ fontWeight: 500, fontSize: 18, color: "#111111", marginBottom: 4 }}>{currentSemInfo.term} courses</h2>
              <p style={{ color: "#737373", fontSize: 13, marginBottom: 14 }}>
                {currentSemInfo.courses.length} courses · {currentSemInfo.credits} credits{is4thSem ? " · click a course for its syllabus" : ""}
              </p>
              <div style={{ background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, overflowX: "auto" }}>
                <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
                  <thead>
                    <tr style={{ textAlign: "left", color: "#737373", fontSize: 13 }}>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Code</th>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Course</th>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Teacher</th>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Type</th>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Credits</th>
                      {!is4thSem && <th style={{ padding: "10px 12px", fontWeight: 500 }}>Grade</th>}
                    </tr>
                  </thead>
                  <tbody>
                    {currentSemInfo.courses.map((course, i) => (
                      <tr key={i} onClick={is4thSem ? () => handleOpenCourseModal(course.code) : undefined}
                        style={{ borderTop: "1px solid #e5e5e5", cursor: is4thSem ? "pointer" : "default" }}>
                        <td style={{ padding: "10px 12px", whiteSpace: "nowrap", color: "#525252" }}>{course.code}</td>
                        <td style={{ padding: "10px 12px", color: "#111111" }}>{course.name}</td>
                        <td style={{ padding: "10px 12px", color: "#525252" }}>{course.teacher}</td>
                        <td style={{ padding: "10px 12px", color: "#525252" }}>{course.type === "lab" ? "Lab" : "Theory"}</td>
                        <td style={{ padding: "10px 12px", color: "#525252" }}>{course.credits}</td>
                        {!is4thSem && <td style={{ padding: "10px 12px", color: "#111111" }}>{course.grade}</td>}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {inspectCourseCode && (
                <CourseDetailModal
                  code={inspectCourseCode}
                  data={courseDetailData}
                  loading={loadingCourseDetail}
                  submittingId={assignmentSubmitting}
                  submittedId={submitSuccess}
                  onSubmit={handleSubmitLabAssignment}
                  onClose={() => { setInspectCourseCode(null); setCourseDetailData(null); }}
                />
              )}
            </div>
          )}

          {/* TAB 3: TRANSCRIPT */}
          {tab === "transcript" && (
            <div>
              <h2 style={{ fontWeight: 500, fontSize: 18, color: "#111111", marginBottom: 4 }}>Results</h2>
              <p style={{ color: "#737373", fontSize: 13, marginBottom: 14 }}>CGPA {user.cgpa ?? "—"}</p>
              <div style={{ background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, overflowX: "auto", maxWidth: 560 }}>
                <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
                  <thead>
                    <tr style={{ textAlign: "left", color: "#737373", fontSize: 13 }}>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Semester</th>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>Credits</th>
                      <th style={{ padding: "10px 12px", fontWeight: 500 }}>GPA</th>
                    </tr>
                  </thead>
                  <tbody>
                    {ALL_SEMESTERS.slice(0, 3).map(sem => (
                      <tr key={sem.number} style={{ borderTop: "1px solid #e5e5e5" }}>
                        <td style={{ padding: "10px 12px", color: "#111111" }}>{sem.term}</td>
                        <td style={{ padding: "10px 12px", color: "#525252" }}>{sem.credits}</td>
                        <td style={{ padding: "10px 12px", color: "#111111" }}>{sem.gpa.toFixed(2)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* TAB 4: PROFILE */}
          {tab === "profile" && (
            <div style={{ display: "flex", flexDirection: "column", gap: 18 }}>
              <div style={{
                background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4,
                padding: "18px 22px", boxShadow: "none",
                display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 12,
              }}>
                <div>
                  <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 2 }}>
                                        <h2 style={{ fontWeight: 600, fontSize: 20, color: "#111111" }}>Profile</h2>
                  </div>
                  <p style={{ color: "#525252", fontSize: 14, fontWeight: 500 }}>
                    Authenticated via {user.authProvider === "google" ? "Google OAuth 2.0 + JWT" : "Bcrypt + Dual JWT"} · Batch {user.batch}
                  </p>
                </div>
                <button
                  id="edit-profile-btn"
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => {
                    setProfileMsg("");
                    setEditingProfile(v => !v);
                  }}
                >
                  {editingProfile ? "Cancel Edit" : "Edit Profile"}
                </button>
              </div>

              {profileMsg && (
                <div style={{
                  background: "#fafafa", border: "1px solid #d4d4d4", borderRadius: 4,
                  padding: "10px 14px", fontSize: 13, color: "#111111", fontWeight: 600,
                }}>
                  {profileMsg}
                </div>
              )}

              {editingProfile && (
                <form
                  onSubmit={handleSaveProfile}
                  style={{
                    background: "#ffffff", border: "1px solid #111111", borderRadius: 4,
                    padding: 22, display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))", gap: 14,
                  }}
                >
                  <div>
                    <label className="input-label">Full Name</label>
                    <input
                      id="edit-name"
                      className="input-field"
                      value={profileForm.full_name}
                      onChange={e => setProfileForm(f => ({ ...f, full_name: e.target.value }))}
                    />
                  </div>
                  <div>
                    <label className="input-label">Phone Number</label>
                    <input
                      id="edit-phone"
                      className="input-field"
                      placeholder="e.g. 017XXXXXXXX"
                      value={profileForm.phone}
                      onChange={e => setProfileForm(f => ({ ...f, phone: e.target.value }))}
                    />
                  </div>
                  <div>
                    <label className="input-label">Residential Hall</label>
                    <input
                      id="edit-hall"
                      className="input-field"
                      placeholder="e.g. Shah Paran Hall"
                      value={profileForm.hall_name}
                      onChange={e => setProfileForm(f => ({ ...f, hall_name: e.target.value }))}
                    />
                  </div>
                  <div style={{ display: "flex", alignItems: "flex-end" }}>
                    <button type="submit" disabled={profileSaving} className="btn btn-primary" style={{ width: "100%", padding: "12px 18px" }}>
                      {profileSaving ? "Saving..." : "Save Profile Changes"}
                    </button>
                  </div>
                </form>
              )}

              <div style={{ background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, padding: 28, boxShadow: "none" }}>
                <div style={{ display: "flex", alignItems: "center", gap: 20, marginBottom: 24, paddingBottom: 20, borderBottom: "1px solid #e5e5e5", flexWrap: "wrap" }}>
                  <div style={{
                    width: 72, height: 72, borderRadius: 4, background: "#f2f2f2",
                    color: "#111111", fontWeight: 600, fontSize: 32, display: "flex",
                    alignItems: "center", justifyContent: "center", flexShrink: 0
                  }}>
                    {user.name.charAt(0)}
                  </div>
                  <div>
                    <h3 style={{ fontWeight: 600, fontSize: 22, color: "#111111", marginBottom: 4 }}>{user.name}</h3>
                    <p style={{ color: "#525252", fontSize: 14, fontWeight: 500 }}>{user.email}</p>
                    <div style={{ display: "flex", gap: 8, marginTop: 8, flexWrap: "wrap" }}>
                      <span style={{ fontSize: 12, fontWeight: 600, padding: "4px 10px", borderRadius: 4, background: "#f2f2f2", color: "#111111" }}>
                        {user.batchLabel} ({user.session})
                      </span>
                      <span style={{ fontSize: 12, fontWeight: 600, padding: "4px 10px", borderRadius: 4, background: "#fafafa", color: "#111111" }}>
                        Section {autoSection} ({autoSection === "B" ? "Even Roll" : "Odd Roll"})
                      </span>
                      <span style={{ fontSize: 12, fontWeight: 600, padding: "4px 10px", borderRadius: 4, background: "#f2f2f2", color: "#404040" }}>
                        {user.authProvider === "google" ? "Google Account" : "Password + JWT"}
                      </span>
                    </div>
                  </div>
                </div>

                <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))", gap: 16 }}>
                  {[
                    { label: "Registration Number", val: user.registration },
                    { label: "Assigned Section", val: `Section ${autoSection} (${autoSection === "B" ? "Even Roll" : "Odd Roll"})` },
                    { label: "Academic Department", val: user.department },
                    { label: "Current Enrolled Semester", val: user.currentSemester },
                    { label: "Academic Session", val: user.session },
                    { label: "Residential Hall", val: user.hallName || "Shah Paran Hall" },
                    { label: "Contact Phone", val: user.phone || "Not set (click Edit Profile)" },
                    { label: "Cumulative CGPA", val: user.cgpa?.toString() ?? "In Progress" },
                  ].map((item, i) => (
                    <div key={i} style={{ background: "#fafafa", padding: "12px 16px", borderRadius: 4, border: "1px solid #e5e5e5" }}>
                      <div style={{ fontSize: 11, fontWeight: 600, color: "#737373", marginBottom: 4 }}>{item.label}</div>
                      <div style={{ fontWeight: 600, fontSize: 15, color: "#111111" }}>{item.val}</div>
                    </div>
                  ))}
                </div>
              </div>

              {/* Active SUST CSE Batches (21-25) Student Directory */}
              <div style={{ background: "#ffffff", border: "1px solid #d4d4d4", borderRadius: 4, padding: 22, boxShadow: "none" }}>
                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 10, marginBottom: 14 }}>
                  <div>
                    <h3 style={{ fontWeight: 600, fontSize: 17, color: "#111111" }}>
                      SUST CSE Active Batches Directory (21–25)
                    </h3>
                    <p style={{ fontSize: 12, color: "#737373" }}>
                      Protected by JWT Bearer token · Zero passwords exposed in JSON
                    </p>
                  </div>
                  <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                    {[
                      { label: "All", val: "" },
                      { label: "CSE 21", val: "2021" },
                      { label: "CSE 22", val: "2022" },
                      { label: "CSE 23", val: "2023" },
                      { label: "CSE 24", val: "2024" },
                      { label: "CSE 25", val: "2025" },
                    ].map(b => (
                      <button
                        key={b.label}
                        type="button"
                        onClick={() => setBatchFilter(b.val)}
                        style={{
                          padding: "5px 11px", borderRadius: 4, fontSize: 12, fontWeight: 600, cursor: "pointer",
                          border: "1px solid #d4d4d4",
                          background: batchFilter === b.val ? "#111111" : "#fafafa",
                          color: batchFilter === b.val ? "#ffffff" : "#525252",
                        }}
                      >
                        {b.label}
                      </button>
                    ))}
                  </div>
                </div>

                <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(250px, 1fr))", gap: 10 }}>
                  {directory.map(st => (
                    <div key={st.id} style={{
                      background: st.id === user.id ? "#f2f2f2" : "#fafafa",
                      border: `1px solid ${st.id === user.id ? "#111111" : "#e5e5e5"}`,
                      borderRadius: 4, padding: "10px 14px",
                    }}>
                      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 4 }}>
                        <span style={{ fontWeight: 600, fontSize: 13, color: "#111111" }}>{st.student?.full_name}</span>
                        <span style={{ fontSize: 11, fontWeight: 600, color: "#111111" }}>{st.student?.batch_label}</span>
                      </div>
                      <div style={{ fontSize: 12, color: "#525252", fontWeight: 500 }}>
                        Roll: {st.student?.reg_no} · Sec {st.student?.section}
                      </div>
                      <div style={{ fontSize: 11, color: "#737373" }}>{st.email}</div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}

          {tab === "notices" && (
            <NoticeBoard regNo={user.registration} role={user.role} batchLabel={user.batchLabel} />
          )}

          {tab === "classroom" && <StudentClassroom batchLabel={user.batchLabel} />}

          {tab === "crpanel" && <CRPanel userName={user.name} />}

          {tab === "election" && <CRElection />}

          {tab === "settings" && (
            <AccountSettings
              email={user.email}
              regNo={user.registration}
              authProvider={user.authProvider}
              onLoggedOutEverywhere={onLogout}
            />
          )}
        </main>
      </div>
    </div>
  );
}


// ─── ROOT APP COMPONENT ────────────────────────────────────────────────────────

export default function App() {
  const [view, setView] = useState<View>("loading");
  const [authMode, setAuthMode] = useState<"login" | "signup">("login");
  const [presetReg, setPresetReg] = useState<string>("");
  const [user, setUser] = useState<User | null>(null);
  const [selectedSemester, setSelectedSemester] = useState<number>(4);
  const [initialTab, setInitialTab] = useState<DashTab | undefined>(undefined);
  const [resetLink, setResetLink] = useState<{ login: string; code: string } | null>(null);

  // Afif: the password reset email links to /?reset=1#login=...&code=...
  // Open the reset form with both filled in, then remove them from the address bar.
  useEffect(() => {
    const url = new URL(window.location.href);
    if (url.searchParams.get("reset") !== "1") return;
    const h = new URLSearchParams(url.hash.replace(/^#/, ""));
    const login = h.get("login") || "";
    const code = h.get("code") || "";
    // Done inside the frame callback: React dev mode runs effects twice, and the
    // address must still contain the link on the second run.
    const id = requestAnimationFrame(() => {
      window.history.replaceState(null, "", url.pathname);
      if (!login || !/^\d{6}$/.test(code)) {
        setView("landing");
        return;
      }
      setResetLink({ login, code });
      setAuthMode("login");
      setView("login");
    });
    return () => cancelAnimationFrame(id);
  }, []);

  // Afif: on page load, log this tab back in (if it was) and reopen its page.
  useEffect(() => {
    let active = true;
    if (new URL(window.location.href).searchParams.get("reset") === "1") return; // handled above
    const saved = readNav<{ view: View; semester: number }>(NAV_KEY);
    restoreSession().then(u => {
      if (!active) return;
      if (!u) {
        setView(saved?.view === "login" || saved?.view === "signup" ? saved.view : "landing");
        if (saved?.view === "signup") setAuthMode("signup");
        return;
      }
      const ui = toUiUser(u);
      setUser(ui);
      if (ui.role === "teacher" || ui.role === "admin") {
        setView("teacher");
      } else {
        setSelectedSemester(saved?.semester || 4);
        setView(saved?.view === "dashboard" ? "dashboard" : "semester-select");
      }
    });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (view !== "loading") saveNav(NAV_KEY, { view, semester: selectedSemester });
  }, [view, selectedSemester]);

  const handleAuthSuccess = useCallback((u: User) => {
    setUser(u);
    setInitialTab(undefined);
    // Day 7: teachers go straight to the Teacher Panel (the server decides the role, not the browser).
    setView(u.role === "teacher" || u.role === "admin" ? "teacher" : "semester-select");
  }, []);

  const handleSelectSemester = useCallback((semNumber: number) => {
    saveNav(TAB_KEY, null); // a new semester opens on its first tab
    setSelectedSemester(semNumber);
    setInitialTab(undefined);
    setView("dashboard");
  }, []);

  const handleOpenProfile = useCallback(() => {
    setSelectedSemester(4);
    setInitialTab("profile");
    setView("dashboard");
  }, []);

  const handleLogout = useCallback(() => {
    void logoutRequest(); // revokes the refresh token on the server
    clearNav();
    setUser(null);
    setInitialTab(undefined);
    setView("landing");
  }, []);

  if (view === "loading") {
    return (
      <div style={{ minHeight: "100vh", display: "flex", alignItems: "center", justifyContent: "center", color: "#737373", fontSize: 14 }}>
        Loading…
      </div>
    );
  }

  if (view === "landing") {
    return (
      <LandingPage
        onLogin={() => {
          setAuthMode("login");
          setPresetReg("");
          setView("login");
        }}
        onSignup={() => {
          setAuthMode("signup");
          setPresetReg("");
          setView("signup");
        }}
      />
    );
  }

  if (view === "login" || view === "signup") {
    return (
      <AuthPage
        mode={authMode}
        presetReg={presetReg}
        resetLink={resetLink}
        onSwitch={() => setAuthMode(m => (m === "login" ? "signup" : "login"))}
        onSuccess={handleAuthSuccess}
        onBack={() => {
          setResetLink(null);
          setView("landing");
        }}
      />
    );
  }

  if (view === "teacher" && user) {
    return (
      <TeacherPanel name={user.name} email={user.email} designation={user.designation ?? ""} role={user.role} onLogout={handleLogout} />
    );
  }

  if (view === "semester-select" && user) {
    return (
      <SemesterSelectPage
        user={user}
        onSelectSemester={handleSelectSemester}
        onOpenProfile={handleOpenProfile}
        onLogout={handleLogout}
      />
    );
  }

  if (view === "dashboard" && user) {
    return (
      <Dashboard
        user={user}
        selectedSemester={selectedSemester}
        initialTab={initialTab}
        onUpdateUser={setUser}
        onChangeSemester={() => setView("semester-select")}
        onLogout={handleLogout}
      />
    );
  }

  return null;
}
