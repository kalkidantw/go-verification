# Go Verification Backend

## Overview
This backend provides secure SMS and email verification for user sign-up or authentication flows. It supports sending and verifying one-time codes via email (Mailtrap) and SMS (Twilio), with built-in expiration and rate limiting.

## Technologies Used
- **Go** (Golang)
- **Gin** (HTTP web framework)
- **GORM** (ORM for Go, with SQLite)
- **SQLite** (local database)
- **Mailtrap** (for email testing)
- **Twilio** (for SMS sending)

## Running Locally
1. **Clone the repo** and `cd` into the project directory.
2. **Install dependencies:**
   ```sh
   go get ./...
   ```
3. **Set up your `.env` file** (see below).
4. **Run the server:**
   ```sh
   go run .
   ```
   The server will start on `http://localhost:8081`.

## .env Example
```
# Mailtrap (Email)
SMTP_HOST=sandbox.smtp.mailtrap.io
SMTP_PORT=587
SMTP_USERNAME=your_mailtrap_username
SMTP_PASSWORD=your_mailtrap_password
MAIL_FROM=no-reply@example.com
MAIL_FROM_NAME=GoVerifyApp

# Twilio (SMS)
TWILIO_ACCOUNT_SID=your_twilio_account_sid
TWILIO_AUTH_TOKEN=your_twilio_auth_token
TWILIO_PHONE_NUMBER=+1XXXXXXXXXX  # Your Twilio SMS-capable number
```

## API Endpoints

### 1. `POST /send-email-code`
**Request:**
```json
{
  "email": "user@example.com"
}
```
**Response:**
- Success: `{ "message": "Code sent to email" }`
- Error: `{ "error": "..." }`

### 2. `POST /verify-email`
**Request:**
```json
{
  "email": "user@example.com",
  "code": "123456"
}
```
**Response:**
- Success: `{ "message": "Email verified" }`
- Error: `{ "error": "Invalid or expired code" }`

### 3. `POST /send-sms-code`
**Request:**
```json
{
  "phone": "+12267399388"
}
```
**Response:**
- Success: `{ "message": "Code sent to phone" }`
- Error: `{ "error": "..." }`

### 4. `POST /verify-phone`
**Request:**
```json
{
  "phone": "+12267399388",
  "code": "123456"
}
```
**Response:**
- Success: `{ "message": "Phone verified" }`
- Error: `{ "error": "Invalid or expired code" }`

## Time-Based Behavior
- **SMS codes expire after 5 minutes.**
- **Resending an SMS code is rate-limited to once per 60 seconds per phone number.**
- Only the most recent code for a phone/email is valid.

## Common Errors & Debugging
- **400 Bad Request:**
  - Missing or invalid input (e.g., phone/email required, sender and recipient numbers are the same)
- **429 Too Many Requests:**
  - You must wait 60 seconds before requesting a new code.
- **401 Unauthorized:**
  - Invalid or expired code.
- **500 Internal Server Error:**
  - Twilio error 21408: `{"error": "SMS sending is restricted to verified numbers or regions on trial accounts."}`
  - Twilio error 21612: `{"error": "Message cannot be sent with the current combination of 'To' and/or 'From' parameters"}`
  - Check your Twilio console for region permissions and verified numbers.
- **Debugging:**
  - All actions and errors are logged to the server console for troubleshooting.

---

**For any issues, check the server logs and ensure your .env values and Twilio/Mailtrap settings are correct.** 