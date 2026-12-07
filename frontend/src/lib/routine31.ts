// SUST CSE Portal - CSE 23, 3/1 (session 2023-24) routine (Afif Zaman Khan, 2023331020)
// official routine protita section er ekta choto list: din, prothom ar shesh
// period, course, room, teacher. Schedule page er din er list ar weekly
// grid eta theke bane. Go backend eo same list ase
// (backend/internal/routine/routine31.go), "ekhon class" ar khali room er jonno.

export const SEMESTER_31 = "3/1 (Session 2023–24)";

export interface Course31 {
  code: string;
  name: string;
  credits: number;
  teacher: string;
  type: "theory" | "lab";
}

// department er 3/1 course list er teacher. routine e initial use hoy.
export const TEACHERS: Record<string, string> = {
  HAC: "Dr. Husne Ara Chowdhury",
  MM: "Md. Masum",
  AAT: "Abdullah Al Thaki",
  MSI: "Md. Shymon Islam",
  FIF: "MD Fahimul Islam Fahim",
};

export const COURSES_5TH: Course31[] = [
  { code: "CSE 0612 3163", name: "Database System", credits: 3, teacher: TEACHERS.HAC, type: "theory" },
  { code: "CSE 0612 3164", name: "Database System Lab", credits: 1.5, teacher: TEACHERS.HAC, type: "lab" },
  { code: "CSE 0613 3135", name: "Operating System and System Programming", credits: 3, teacher: TEACHERS.MM, type: "theory" },
  { code: "CSE 0613 3136", name: "Operating System and System Programming Lab", credits: 1.5, teacher: TEACHERS.MM, type: "lab" },
  { code: "CSE 0613 3141", name: "Software Engineering and Design Patterns", credits: 3, teacher: TEACHERS.AAT, type: "theory" },
  { code: "CSE 0613 3142", name: "Software Engineering and Design Patterns Lab", credits: 1.5, teacher: TEACHERS.AAT, type: "lab" },
  { code: "CSE 0619 3193", name: "Artificial Intelligence", credits: 3, teacher: TEACHERS.MSI, type: "theory" },
  { code: "CSE 0619 3194", name: "Artificial Intelligence Lab", credits: 1.5, teacher: TEACHERS.MSI, type: "lab" },
  { code: "CSE 0714 3177", name: "Microprocessor & Interfacing", credits: 3, teacher: TEACHERS.FIF, type: "theory" },
  { code: "CSE 0714 3178", name: "Microprocessor & Interfacing Lab", credits: 1.5, teacher: TEACHERS.FIF, type: "lab" },
];

export const ROOMS_31 = ["Gallery 2", "Room 629", "Lab 303", "Lab 304", "Lab 630"];

// [din (0 = robibar), prothom period, shesh period, code, room, teacher]
type Slot = [number, number, number, string, string, string];

const ROUTINE_A: Slot[] = [
  [0, 1, 2, "CSE 0612 3164", "Lab 630", "HAC"],
  [0, 4, 5, "CSE 0613 3141", "Room 629", "AAT"],
  [0, 7, 7, "CSE 0613 3135", "Gallery 2", "MM"],
  [0, 8, 9, "CSE 0619 3193", "Room 629", "MSI"],
  [1, 1, 2, "CSE 0612 3164", "Lab 630", "HAC"],
  [1, 5, 5, "CSE 0613 3141", "Room 629", "AAT"],
  [1, 7, 7, "CSE 0612 3163", "Gallery 2", "HAC"],
  [1, 8, 8, "CSE 0714 3177", "Gallery 2", "FIF"],
  [2, 1, 3, "CSE 0714 3178", "Lab 303", "FIF"],
  [2, 4, 5, "CSE 0613 3135", "Gallery 2", "MM"],
  [2, 7, 9, "CSE 0619 3194", "Lab 304", "MSI"],
  [3, 1, 2, "CSE 0612 3163", "Gallery 2", "HAC"],
  [3, 3, 3, "CSE 0619 3193", "Gallery 2", "MSI"],
  [3, 7, 9, "CSE 0613 3142", "Lab 303", "AAT"],
  [4, 2, 3, "CSE 0714 3177", "Gallery 2", "FIF"],
  [4, 7, 9, "CSE 0613 3136", "Lab 630", "MM"],
];

const ROUTINE_B: Slot[] = [
  [0, 4, 5, "CSE 0613 3141", "Room 629", "AAT"],
  [0, 7, 7, "CSE 0613 3135", "Gallery 2", "MM"],
  [0, 8, 9, "CSE 0619 3193", "Room 629", "MSI"],
  [1, 1, 3, "CSE 0714 3178", "Lab 303", "FIF"],
  [1, 5, 5, "CSE 0613 3141", "Room 629", "AAT"],
  [1, 7, 7, "CSE 0612 3163", "Gallery 2", "HAC"],
  [1, 8, 8, "CSE 0714 3177", "Gallery 2", "FIF"],
  [2, 1, 2, "CSE 0612 3164", "Lab 630", "HAC"],
  [2, 4, 5, "CSE 0613 3135", "Gallery 2", "MM"],
  [2, 7, 9, "CSE 0613 3136", "Lab 630", "MM"],
  [3, 1, 2, "CSE 0612 3163", "Gallery 2", "HAC"],
  [3, 3, 3, "CSE 0619 3193", "Gallery 2", "MSI"],
  [3, 7, 9, "CSE 0619 3194", "Lab 304", "MSI"],
  [4, 2, 3, "CSE 0714 3177", "Gallery 2", "FIF"],
  [4, 4, 5, "CSE 0612 3164", "Lab 630", "HAC"],
  [4, 7, 9, "CSE 0613 3142", "Lab 303", "AAT"],
];

// period shuru midnight theke minute e; protita 45 minute. period 6 lunch.
const START: Record<number, number> = { 1: 540, 2: 585, 3: 630, 4: 675, 5: 720, 7: 825, 8: 870, 9: 915 };

function clock(min: number): string {
  const h = Math.floor(min / 60);
  const m = min % 60;
  const h12 = h > 12 ? h - 12 : h;
  return `${String(h12).padStart(2, "0")}:${String(m).padStart(2, "0")} ${h >= 12 ? "PM" : "AM"}`;
}

export interface ClassEntry {
  time: string;
  endTime: string;
  course: string;
  courseCode: string;
  room: string;
  teacher: string;
  type: "theory" | "lab";
  periods: string;
}

const courseOf = (code: string) => COURSES_5TH.find(c => c.code === code);

// ek section er ek diner class (0 = robibar ... 4 = brihoshpotibar).
export function classesOn(day: number, section: "A" | "B"): ClassEntry[] {
  return (section === "A" ? ROUTINE_A : ROUTINE_B)
    .filter(s => s[0] === day)
    .sort((x, y) => x[1] - y[1])
    .map(([, from, to, code, room, teacher]) => ({
      time: clock(START[from]),
      endTime: clock(START[to] + 45),
      course: courseOf(code)?.name ?? code,
      courseCode: code,
      room,
      teacher: TEACHERS[teacher] ?? teacher, // din er list e pura nam; grid e initial
      type: courseOf(code)?.type ?? "theory",
      periods: from === to ? `Period ${from}` : `Periods ${from}–${to}`,
    }));
}

export interface GridCell {
  title: string;
  room?: string;
  teacher?: string;
  type: "lab" | "theory" | "break" | "empty";
  colSpan: number;
}

// weekly grid er ekta row: 9 column, 6 number column lunch. pash pashi
// khali period mile ekta khali ghor hoy (kintu lunch er opar na).
export function gridRow(day: number, section: "A" | "B"): GridCell[] {
  const slots = (section === "A" ? ROUTINE_A : ROUTINE_B).filter(s => s[0] === day);
  const cells: GridCell[] = [];
  let p = 1;
  while (p <= 9) {
    if (p === 6) {
      cells.push({ title: "Lunch", type: "break", colSpan: 1 });
      p++;
      continue;
    }
    const s = slots.find(x => x[1] === p);
    if (s) {
      cells.push({ title: s[3], room: s[4], teacher: s[5], type: courseOf(s[3])?.type ?? "theory", colSpan: s[2] - s[1] + 1 });
      p = s[2] + 1;
      continue;
    }
    const last = cells[cells.length - 1];
    if (last && last.type === "empty" && p !== 7) last.colSpan++;
    else cells.push({ title: "—", type: "empty", colSpan: 1 });
    p++;
  }
  return cells;
}
