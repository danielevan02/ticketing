package ticket

import (
	"errors"
	"time"
)

var ErrTicketNotFound = errors.New("ticket not found")

type Ticket struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Title string `gorm:"size:200;not null" json:"title"`
	Description string `gorm:"type:text;not null" json:"description"`
	Type string `gorm:"size:30;not null;default:bug" json:"type"`
	Priority string `gorm:"size:20;not null;default:medium" json:"priority"`
	Status string `gorm:"size:30;not null;default:open" json:"status"`
	Reporter string `gorm:"size:100;not null" json:"reporter"`
	Assignee string `gorm:"size:100;default:''" json:"assignee"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CreateTicketRequest struct {
	Title string `json:"title" binding:"required,min=4,max=200"`
	Description string `json:"description" binding:"required,min=10"`
	Type string `json:"type" binding:"required,oneof=bug ui_ux feature improvement"`
	Priority string `json:"priority" binding:"required,oneof=low medium high urgent"`
	Reporter string `json:"reporter" binding:"required,min=2,max=100"`
	Assignee string `json:"assignee" binding:"omitempty,max=100"`
}

type UpdateTicketRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=4,max=200"`
	Description *string `json:"description" binding:"omitempty,min=10"`
	Type        *string `json:"type" binding:"omitempty,oneof=bug ui_ux feature improvement"`
	Priority    *string `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	Status      *string `json:"status" binding:"omitempty,oneof=open in_progress in_review done"`
	Assignee    *string `json:"assignee" binding:"omitempty,max=100"`
}

type TicketFilter struct {
	Status   string `form:"status" binding:"omitempty,oneof=open in_progress in_review done"`
	Type     string `form:"type" binding:"omitempty,oneof=bug ui_ux feature improvement"`
	Priority string `form:"priority" binding:"omitempty,oneof=low medium high urgent"`
	Search   string `form:"q" binding:"omitempty,max=100"`
}