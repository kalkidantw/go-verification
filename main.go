package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	InitDB()

	r := gin.Default()

	// Routes
	r.POST("/send-email-code", SendEmailCode)
	r.POST("/verify-email", VerifyEmail)
	r.POST("/send-sms-code", SendSMSCode)
	r.POST("/verify-phone", VerifyPhone)

	r.Run(":8081")
}

