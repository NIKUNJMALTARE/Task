package models

import "time"


type Itinerary struct {
    ID         string         `json:"id"`
    UserID     string         `json:"user_id"`
    Title      string         `json:"title" validate:"required"`
    StartDate  time.Time      `json:"start_date" validate:"required"`
    EndDate    time.Time      `json:"end_date" validate:"required,gtfield=StartDate"`
    Days       []ItineraryDay `json:"days" validate:"required,dive"`
    Hotels     []Hotel        `json:"hotels"`
    Flights    []Flight       `json:"flights"`
    Transfers  []Transfer     `json:"transfers"`
    Payments   []PaymentPlan  `json:"payments"`
    Inclusions []string       `json:"inclusions"`
    Exclusions []string       `json:"exclusions"`
    CreatedAt  time.Time      `json:"created_at"`
}

type ItineraryDay struct {
    DayNumber  int        `json:"day_number" validate:"required,min=1"`
    Date       time.Time  `json:"date" validate:"required"`
    Activities []Activity `json:"activities"`
}

type Activity struct {
    TimeOfDay string `json:"time_of_day" validate:"required,oneof=morning afternoon evening"`
    Title     string `json:"title" validate:"required"`
    Desc      string `json:"description" validate:"required"`
    Location  string `json:"location" validate:"required"`
}

type Hotel struct {
    Name     string    `json:"name" validate:"required"`
    City     string    `json:"city" validate:"required"`
    CheckIn  time.Time `json:"check_in" validate:"required"`
    CheckOut time.Time `json:"check_out" validate:"required,gtfield=CheckIn"`
    Nights   int       `json:"nights" validate:"required,min=1"`
}

type Flight struct {
    Airline      string    `json:"airline" validate:"required"`
    FlightNumber string    `json:"flight_number" validate:"required"`
    From         string    `json:"from" validate:"required"`
    To           string    `json:"to" validate:"required"`
    Departure    time.Time `json:"departure" validate:"required"`
    Arrival      time.Time `json:"arrival" validate:"required,gtfield=Departure"`
}

type Transfer struct {
    Pickup string    `json:"pickup" validate:"required"`
    Drop   string    `json:"drop" validate:"required"`
    Mode   string    `json:"mode" validate:"required"`
    Time   time.Time `json:"time" validate:"required"`
}

type PaymentPlan struct {
    InstallmentNumber int       `json:"installment_number" validate:"required,min=1"`
    Amount            float64   `json:"amount" validate:"required,gt=0"`
    DueDate           time.Time `json:"due_date" validate:"required"`
}