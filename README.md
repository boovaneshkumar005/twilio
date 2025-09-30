
---

# Twilio Project (Golang)

A **Golang-based backend application** demonstrating the integration of **Twilio** for:

1. **Login OTP verification via SMS**
2. **Promotional WhatsApp messages with scheduled delivery**

This project uses a clean **folder structure**, **service abstraction**, and a **cron-based scheduler** for promotions.

---

## **Table of Contents**

* [Features](#features)
* [Folder Structure](#folder-structure)
* [Twilio Integration](#twilio-integration)
* [Environment Setup](#environment-setup)
* [Running the Project](#running-the-project)
* [API Endpoints](#api-endpoints)
* [Scheduler](#scheduler)
* [Future Improvements](#future-improvements)

---

## **Features**

1. **OTP Login Verification**

   * User enters phone number.
   * Backend generates a 6-digit OTP and sends it via **Twilio SMS**.
   * User submits OTP → backend verifies it → login succeeds.

2. **Promotional WhatsApp Messages**

   * Sends discounts or promotional messages via **Twilio WhatsApp API**.
   * Messages are sent automatically using a **cron scheduler**.

3. **Twilio Abstraction**

   * Twilio client abstracted into a service.
   * Separate services for OTP and promotional messages.

4. **Clean, Scalable Architecture**

   * REST API using **mux router**.
   * Configurations loaded from `.env`.
   * Easy to extend for multiple promotions or multi-channel messaging.

---

## **Folder Structure**

```
twilio-project/
├── cmd/
│   └── main.go                # Entry point
├── config/
│   └── config.go              # Load environment variables
├── internal/
│   ├── otp/
│   │   ├── otp.go             
│   │   └── otp_service.go     
│   ├── promotion/
│   │   ├── promotion.go       
│   │   └── promotion_service.go 
│   ├── twilio/
│   │   └── twilio_client.go   
│   ├── scheduler/
│   │   └── scheduler.go       
│   └── db/
│       └── db.go              
├── scripts/
│   └── migrate.go             
├── go.mod
├── go.sum
└── .env                       
```

---

## **Twilio Integration**

1. **Twilio SMS for OTP**

   * Twilio SDK is used to send OTP messages programmatically.
   * OTPService generates a 6-digit code and sends it to the user’s phone.

2. **Twilio WhatsApp for Promotions**

   * Promotional messages are sent via Twilio WhatsApp sandbox/business number.
   * Messages are templated using a `Promotion` struct for easy updates.

3. **Abstraction Layer**

   * `twilio_client.go` handles all Twilio API calls.
   * Services (`otp_service.go` and `promotion_service.go`) use this client, keeping Twilio API details hidden from business logic.

---

## **Environment Setup**

Create a `.env` file:

```dotenv
TWILIO_ACCOUNT_SID=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
TWILIO_AUTH_TOKEN=your_auth_token_here
TWILIO_SMS_FROM=+1234567890
TWILIO_WHATSAPP_FROM=whatsapp:+1234567890
DATABASE_URL=postgres://username:password@localhost:5432/twilioproject?sslmode=disable
PROMOTION_SCHEDULE=0 9 * * *  # daily at 9 AM
```

---

## **Running the Project**

1. Install dependencies:

```bash
go mod tidy
```

2. Run database migration:

```bash
go run scripts/migrate.go
```

3. Start the backend server:

```bash
go run cmd/main.go
```

Server will start at **`http://localhost:8080`**

---

## **API Endpoints**

| Endpoint          | Method | Description                 | Body Example                                    |
| ----------------- | ------ | --------------------------- | ----------------------------------------------- |
| `/api/send-otp`   | POST   | Sends OTP to a phone number | `{ "phone": "+911234567890" }`                  |
| `/api/verify-otp` | POST   | Verifies OTP                | `{ "phone": "+911234567890", "otp": "123456" }` |

---

## **Scheduler**

* **Promotional messages** are sent automatically using **robfig/cron**.
* Cron schedule is configurable via `.env` (`PROMOTION_SCHEDULE`).
* Every execution fetches the customer list (can be extended to fetch dynamically from DB) and sends WhatsApp promotions.

---

## **Future Improvements**

1. Store **OTP codes and customers** in database instead of in-memory maps.
2. Add **email promotions** via **Twilio SendGrid**.
3. Add **admin dashboard** to trigger promotions manually.
4. Implement **logging and retry mechanisms** for failed messages.
5. Add **unit and integration tests** for Twilio services.

---

This README explains:

* **What Twilio is used for**
* **How it’s integrated** into the project
* **Project functionalities** and how to run the system

---
