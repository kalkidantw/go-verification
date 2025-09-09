package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

// POST /send-email-code
func SendEmailCode(c *gin.Context) {
	var req SendRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email is required"})
		return
	}

	code := GenerateCode()
	expiry := time.Now().Add(5 * time.Minute)

	// Log what will be stored
	log.Printf("[SendEmailCode] Storing code: email=%s, code=%s, expiry=%s", req.Email, code, expiry.Format(time.RFC3339))

	_, err := DB.Exec(
		`INSERT INTO verification_codes (email, code, expires_at) VALUES (?, ?, ?)`,
		req.Email, code, expiry,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save code"})
		return
	}

	if err := SendEmail(req.Email, code); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Code sent to email"})
}

// POST /verify-email
func VerifyEmail(c *gin.Context) {
	var req VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email and code required"})
		return
	}

	var dbCode string
	var expiresAt time.Time
	row := DB.QueryRow(
		`SELECT code, expires_at FROM verification_codes WHERE email = ? ORDER BY id DESC LIMIT 1`,
		req.Email,
	)
	err := row.Scan(&dbCode, &expiresAt)
	log.Printf("[VerifyEmail] Retrieved: email=%s, dbCode=%s, expiresAt=%s, reqCode=%s, now=%s", req.Email, dbCode, expiresAt.Format(time.RFC3339), req.Code, time.Now().Format(time.RFC3339))
	if err != nil || dbCode != req.Code || time.Now().After(expiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired code"})
		return
	}

	_, err = DB.Exec(`UPDATE users SET email_verified = 1 WHERE email = ?`, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Email verified"})
}

// POST /send-sms-code
func SendSMSCode(c *gin.Context) {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[SendSMSCode] Invalid request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone is required"})
		return
	}

	if req.Phone == "" {
		log.Printf("[SendSMSCode] No phone provided in request body")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone is required"})
		return
	}

	from := os.Getenv("TWILIO_PHONE_NUMBER")
	to := req.Phone

	if from == "" {
		log.Printf("[SendSMSCode] TWILIO_PHONE_NUMBER is not set in .env")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Sender number is not configured"})
		return
	}

	if from == to {
		log.Printf("[SendSMSCode] Sender and recipient numbers are the same: %s", from)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Sender and recipient numbers must be different"})
		return
	}

	// Rate limiting: check if a code was sent in the last 60 seconds
	var recentCode VerificationCode
	if err := GormDB.Where("phone = ?", to).Order("created_at desc").First(&recentCode).Error; err == nil {
		if time.Since(recentCode.CreatedAt) < 60*time.Second {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "You must wait 60 seconds before requesting a new code."})
			return
		}
	}

	code := GenerateCode()
	expiry := time.Now().Add(5 * time.Minute)

	log.Printf("[SendSMSCode] Attempting to send code: from=%s, to=%s, code=%s, expiry=%s", from, to, code, expiry.Format(time.RFC3339))

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: os.Getenv("TWILIO_ACCOUNT_SID"),
		Password: os.Getenv("TWILIO_AUTH_TOKEN"),
	})
	params := &openapi.CreateMessageParams{}
	params.SetTo(to)
	params.SetFrom(from)
	params.SetBody("Your verification code is: " + code)

	_, err := client.Api.CreateMessage(params)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "21408") {
			log.Printf("[SendSMSCode] Twilio region/verification error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "SMS sending is restricted to verified numbers or regions on trial accounts."})
			return
		}
		log.Printf("[SendSMSCode] Failed to send SMS: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send SMS", "twilio_error": errMsg})
		return
	}

	// Store code with GORM
	newCode := VerificationCode{
		Phone:     to,
		Code:      code,
		ExpiresAt: expiry,
	}
	if err := GormDB.Create(&newCode).Error; err != nil {
		log.Printf("[SendSMSCode] Failed to save code: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save code"})
		return
	}

	log.Printf("[SendSMSCode] Code sent successfully: from=%s, to=%s, code=%s, expiry=%s", from, to, code, expiry.Format(time.RFC3339))
	c.JSON(http.StatusOK, gin.H{"message": "Code sent to phone"})
}

// POST /verify-phone
func VerifyPhone(c *gin.Context) {
	var req VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone and code required"})
		return
	}

	var code VerificationCode
	err := GormDB.Where("phone = ?", req.Phone).Order("created_at desc").First(&code).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired code"})
		return
	}

	if time.Since(code.CreatedAt) > 5*time.Minute || time.Now().After(code.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "The verification code has expired. Please request a new one."})
		return
	}

	if code.Code != req.Code {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired code"})
		return
	}

	_, err = DB.Exec(`UPDATE users SET phone_verified = 1 WHERE phone = ?`, req.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Phone verified"})
}

