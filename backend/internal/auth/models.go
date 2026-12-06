package auth

import "time"

// SignupRequest is the public student self-registration payload.
// Role is NOT accepted from the client: every self-signup becomes a "student".
// (If we accepted "role", anyone could sign up as "admin".)
type SignupRequest struct {
	RegNo           string `json:"reg_no" validate:"required"`
	FullName        string `json:"full_name" validate:"required"`
	Email           string `json:"email" validate:"omitempty,email,max=255"` // must be <reg>@student.sust.edu (filled if empty)
	Password        string `json:"password" validate:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required"`
	OTP             string `json:"otp" validate:"max=10"`          // code from the email
	EmailToken      string `json:"email_token" validate:"max=512"` // from /auth/signup/send-code
}

// LoginRequest: "login" can be either the registration number or the email.
type LoginRequest struct {
	Login    string `json:"login" validate:"required,max=255"`
	Password string `json:"password" validate:"required,max=72"`
}

// RefreshRequest represents token refresh payload
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// LogoutRequest represents logout payload
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// ChangePasswordRequest represents password update payload
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required"`
}

// UpdateProfileRequest lets a logged-in student update their own profile fields.
type UpdateProfileRequest struct {
	FullName string `json:"full_name" validate:"required,min=3,max=100"`
	Phone    string `json:"phone" validate:"max=30"`
	HallName string `json:"hall_name" validate:"max=100"`
}

// GoogleLoginRequest handles Google Identity Services login / first-time SUST roll linking.
type GoogleLoginRequest struct {
	IDToken      string `json:"id_token"`
	PendingToken string `json:"pending_token"`
	RegNo        string `json:"reg_no"`
	DemoEmail    string `json:"demo_email"`
	DemoName     string `json:"demo_name"`
}

// StudentProfileBrief provides complete student profile details derived from their batch & DB.
type StudentProfileBrief struct {
	StudentID       string `json:"student_id,omitempty"`
	RegNo           string `json:"reg_no,omitempty"`
	FullName        string `json:"full_name,omitempty"`
	Batch           string `json:"batch,omitempty"`
	BatchLabel      string `json:"batch_label,omitempty"`
	Session         string `json:"session,omitempty"`
	Section         string `json:"section,omitempty"`
	SemesterNumber  int    `json:"semester_number,omitempty"`
	CurrentSemester string `json:"current_semester,omitempty"`
	Department      string `json:"department,omitempty"`
	HallName        string `json:"hall_name,omitempty"`
	Phone           string `json:"phone,omitempty"`
	AuthProvider    string `json:"auth_provider,omitempty"`
}

// TeacherProfileBrief provides essential teacher details
type TeacherProfileBrief struct {
	TeacherID   string `json:"teacher_id,omitempty"`
	TeacherCode string `json:"teacher_code,omitempty"`
	FullName    string `json:"full_name,omitempty"`
	Designation string `json:"designation,omitempty"`
}

// UserResponse is the SAFE user data we send to the browser.
// Notice there is no password / password_hash field here at all, so it is
// impossible to leak the password through the JSON response.
type UserResponse struct {
	ID        string               `json:"id"`
	Email     string               `json:"email"`
	Role      string               `json:"role"`
	Student   *StudentProfileBrief `json:"student,omitempty"`
	Teacher   *TeacherProfileBrief `json:"teacher,omitempty"`
	Pending   bool                 `json:"pending,omitempty"` // waiting for CR approval
	CreatedAt time.Time            `json:"created_at"`
}

// LoginResponse represents the successful login payload
type LoginResponse struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    time.Time    `json:"expires_at"`
}
