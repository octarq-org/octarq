package approval

import "time"

const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusDenied    = "denied"
	StatusConsumed  = "consumed"
	StatusCancelled = "cancelled"
	StatusRevoked   = "revoked"
)

type ApprovalRequest struct {
	ID          uint      `gorm:"primaryKey"`
	OrgID       uint      `gorm:"index;not null"`
	ActorID     uint      `gorm:"not null"`
	Endpoint    string    `gorm:"size:128;not null"`
	Method      string    `gorm:"size:16;not null"`
	Path        string    `gorm:"size:512;not null"`
	InputHash   string    `gorm:"size:64;index;not null"`
	InputJSON   string    `gorm:"type:text;not null"`
	Status      string    `gorm:"size:16;index;not null"`
	TokenHash   string    `gorm:"size:64;index"`
	RequestedAt time.Time `gorm:"not null"`
	ExpiresAt   time.Time `gorm:"not null"`
	DecidedBy   uint
	DecidedAt   *time.Time
}

func (ApprovalRequest) TableName() string { return "approval_requests" }
