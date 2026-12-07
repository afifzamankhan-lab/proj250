package auth

import "time"

// SignupRequest: public student register er body.
// client theke role nei NA: nije sign up korle sobai "student".
// (role nile jekeu "admin" hoye sign up korte parto)
type SignupRequest struct {
	RegNo           string `json:"reg_no" validate:"required"`
	FullName        string `json:"full_name" validate:"required"`
	Email           string `json:"email" validate:"omitempty,email,max=255"` // hote hobe <reg>@student.sust.edu (khali thakle bhore dei)
	Password        string `json:"password" validate:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required"`
	OTP             string `json:"otp" validate:"max=10"`          // email er code
	EmailToken      string `json:"email_token" validate:"max=512"` // /auth/signup/send-code theke
}

// LoginRequest: "login" e reg no ba email duitai cholbe.
type LoginRequest struct {
	Login    string `json:"login" validate:"required,max=255"`
	Password string `json:"password" validate:"required,max=72"`
}

// RefreshRequest: token refresh er body
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// LogoutRequest: logout er body
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// ChangePasswordRequest: password bodlanor body
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required"`
}

// UpdateProfileRequest: login kora student nijer profile bodlay.
type UpdateProfileRequest struct {
	FullName string `json:"full_name" validate:"required,min=3,max=100"`
	Phone    string `json:"phone" validate:"max=30"`
	HallName string `json:"hall_name" validate:"max=100"`
}

// GoogleLoginRequest: Google login / prothombar SUST roll link kora.
type GoogleLoginRequest struct {
	IDToken      string `json:"id_token"`
	PendingToken string `json:"pending_token"`
	RegNo        string `json:"reg_no"`
	DemoEmail    string `json:"demo_email"`
	DemoName     string `json:"demo_name"`
}

// StudentProfileBrief: student er profile, batch ar DB theke.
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

// TeacherProfileBrief: teacher er dorkari info
type TeacherProfileBrief struct {
	TeacherID   string `json:"teacher_id,omitempty"`
	TeacherCode string `json:"teacher_code,omitempty"`
	FullName    string `json:"full_name,omitempty"`
	Designation string `json:"designation,omitempty"`
}

// UserResponse: browser e ja pathai, ei data SAFE.
// ekhane password / password_hash field i nai, tai JSON response diye
// password leak howa shombhob na.
type UserResponse struct {
	ID        string               `json:"id"`
	Email     string               `json:"email"`
	Role      string               `json:"role"`
	Student   *StudentProfileBrief `json:"student,omitempty"`
	Teacher   *TeacherProfileBrief `json:"teacher,omitempty"`
	Pending   bool                 `json:"pending,omitempty"` // CR approval er opekkhay
	CreatedAt time.Time            `json:"created_at"`
}

// LoginResponse: login thik hole ja ferot dei
type LoginResponse struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresAt    time.Time    `json:"expires_at"`
}
