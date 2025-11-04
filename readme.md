# Itinerary Builder API (Golang)

A modular **Golang-based REST API** that allows users to build, view, update, and delete travel itineraries. The system supports day-wise trip details, including hotels, flights, activities, transfers, payment plans, and inclusions/exclusions — and can generate a formatted PDF itinerary.


# Project Overview
This project implements a backend API to manage itineraries using an in-memory data store. Each itinerary belongs to a specific user and supports CRUD operations. The API can also generate a PDF version of any itinerary and store it in the `/output` directory.


# Folder Structure

Task/
│
├── cmd/
│   └── main.go                 # Entry point - starts the HTTP server
│
├── internal/
│   ├── handlers/
│   │   └── itinerary.go        # Handles HTTP requests (CRUD + PDF)
│   ├── models/
│   │   └── models.go           # Defines data models and validation tags
│   ├── routes/
│   │   └── routes.go           # Defines all API routes
│   ├── services/
│   │   └── storage.go          # Business logic and in-memory data store
│   └── utils/
│       ├── pdf.go              # Generates PDF itinerary using gofpdf
│       └── validation.go       # Converts validation errors into readable text
│
├── output/                     # Stores generated PDF itineraries
├── samples/
│   └── sample_itinerary.json   # Example JSON for POST requests
├── go.mod                      # Go module configuration
└── README.md                   # Documentation (this file)


# File Responsibilities

### `cmd/main.go`
Starts the HTTP server and initializes routes.

### `internal/routes/routes.go`
Defines all endpoints and maps them to corresponding handler functions.

### `internal/handlers/itinerary.go`
Contains all route handler functions for:
- Creating itineraries
- Fetching itineraries
- Updating itineraries
- Deleting itineraries
- Generating PDF files

### `internal/models/models.go`
Defines all data models such as **Itinerary**, **Hotel**, **Flight**, **Activity**, etc., along with validation rules.

### `internal/services/storage.go`
Implements CRUD logic using an in-memory data store. Uses a thread-safe map and sync locks for safe access.

### `internal/utils/pdf.go`
Generates a well-formatted PDF file using **gofpdf** and saves it to `/output/`.

### `internal/utils/validation.go`
Converts raw validation errors into human-readable messages.

Example output:
Field 'Title' failed on the 'required' rule; Field 'Days' failed on the 'required' rule;
This helps keep responses user-friendly and makes debugging easier.

### `samples/sample_itinerary.json`
Example JSON input for creating an itinerary using POST requests.


# Setup Instructions

# 1. Install Go
Ensure you have Go installed

# 2. Install Dependencies
command- go mod tidy

# 3. Run the Server
command- go run cmd/main.go

The server will start at:
http://localhost:8080


# API Endpoints

### Base URL: `http://localhost:8080/api/v1/itineraries`

# Create Itinerary
**POST** → `http://localhost:8080/api/v1/itineraries`

# Get All Itineraries
**GET** → `http://localhost:8080/api/v1/itineraries`

# Get One Itinerary
**GET** → `http://localhost:8080/api/v1/itineraries/:id`

# Update Itinerary
**PUT** → `http://localhost:8080/api/v1/itineraries/:id`

# Delete Itinerary
**DELETE** → `http://localhost:8080/api/v1/itineraries/:id`

# Generate PDF
**POST** → `http://localhost:8080/api/v1/itineraries/:id/generate-pdf`
- The generated file will appear in /output


# Summary
This project demonstrates how to build a **complete backend service** in **Go**, 
- Modular structure (`handlers`, `routes`, `services`)
- RESTful routes
- Request validation
- In-memory storage
- PDF report generation