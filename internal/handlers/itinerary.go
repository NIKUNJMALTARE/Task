package handlers

import (
    "encoding/json"
    "io"
    "net/http"
    "time"

    "github.com/google/uuid"
    "github.com/gorilla/mux"
    "github.com/go-playground/validator/v10"

    "task/internal/models"
    "task/internal/services"
    "task/internal/utils"
)

var validate = validator.New()

// CreateItinerary
func CreateItinerary(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    var it models.Itinerary
    if err := json.Unmarshal(body, &it); err != nil {
        http.Error(w, "invalid JSON", http.StatusBadRequest)
        return
    }
    it.ID = uuid.New().String()
    it.UserID = uuid.New().String()
    it.CreatedAt = time.Now()
    if err := validate.Struct(it); err != nil {
        http.Error(w, utils.ValidationErrorToString(err), http.StatusBadRequest)
        return
    }
    services.SaveItinerary(it)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(it)
}

// ListItineraries
func ListItineraries(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("user_id")
    res := services.ListItinerariesByUser(userID)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(res)
}

// GetItinerary
func GetItinerary(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    it, err := services.GetItineraryByID(id)
    if err != nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(it)
}

// UpdateItinerary
func UpdateItinerary(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    _, err := services.GetItineraryByID(id)
    if err != nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    body, _ := io.ReadAll(r.Body)
    var it models.Itinerary
    if err := json.Unmarshal(body, &it); err != nil {
        http.Error(w, "invalid JSON", http.StatusBadRequest)
        return
    }
    it.ID = id
    it.CreatedAt = time.Now()
    if err := validate.Struct(it); err != nil {
        http.Error(w, utils.ValidationErrorToString(err), http.StatusBadRequest)
        return
    }
    services.SaveItinerary(it)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(it)
}

// DeleteItinerary   
func DeleteItinerary(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    if err := services.DeleteItineraryByID(id); err != nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

// GeneratePDF
func GeneratePDF(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    it, err := services.GetItineraryByID(id)
    if err != nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    path, err := utils.GenerateItineraryPDF(it)
    if err != nil {
        http.Error(w, "failed to generate pdf", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"pdf_path": path})
}