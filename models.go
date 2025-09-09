package main

import (
	"time"
	"gorm.io/gorm"
)

// VerificationCode is the GORM model for SMS/email verification codes
// TableName: verification_codes
// Fields: ID, Email, Phone, Code, ExpiresAt, CreatedAt, UpdatedAt
// Only the most recent code per phone/email is used for validation

type VerificationCode struct {
	ID        uint           `gorm:"primaryKey"`
	Email     string         `gorm:"index"`
	Phone     string         `gorm:"index"`
	Code      string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// For /send-email-code and /send-sms-code
type SendRequest struct {
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// For /verify-email and /verify-phone
type VerifyRequest struct {
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
	Code  string `json:"code"`
}
