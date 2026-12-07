// Package notice - Afif Zaman Khan (2023331020), Day 6
// batch onujayi notice board: CR ar teacher post kore, student nijer batch er feed pore.
package notice

import "time"

// Notice: notice board e dekhano ekta ghoshona.
type Notice struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`     // Academic, Exam, Class, Event, General
	TargetBatch string    `json:"target_batch"` // "2023" ba "all"
	IsUrgent    bool      `json:"is_urgent"`
	AuthorID    string    `json:"-"` // shudhu bhitore: browser e kokhono pathai na
	AuthorName  string    `json:"author_name"`
	AuthorRegNo string    `json:"author_reg_no,omitempty"`
	AuthorRole  string    `json:"author_role"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateRequest: POST /api/v1/notices er JSON body.
// "author" field nai: author sob shomoy verified JWT theke ashe,
// tai keu onno karo name notice dite pare na.
type CreateRequest struct {
	Title       string `json:"title" validate:"required"`
	Content     string `json:"content" validate:"required"`
	Category    string `json:"category" validate:"required"`
	TargetBatch string `json:"target_batch" validate:"required"`
	IsUrgent    bool   `json:"is_urgent"`
}

// Author: JWT theke login kora user (shathe tar nam).
type Author struct {
	UserID string
	Role   string
	RegNo  string
	Name   string
}

// Permissions: frontend "Post Notice" form dekhabe kina.
type Permissions struct {
	CanPost        bool     `json:"can_post"`
	IsCR           bool     `json:"is_cr"`
	AllowedBatches []string `json:"allowed_batches"`
}

// API je category nibe (baki sob reject).
var Categories = []string{"Academic", "Exam", "Class", "Event", "General"}
