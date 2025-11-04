package routes

import (
    "net/http"
    "github.com/gorilla/mux"
    "task/internal/handlers"
)

func NewRouter() *mux.Router {
    r := mux.NewRouter()

    //Health Route
    r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    }).Methods("GET")

    api := r.PathPrefix("/api/v1").Subrouter()

    api.HandleFunc("/itineraries", handlers.CreateItinerary).Methods("POST")
    api.HandleFunc("/itineraries", handlers.ListItineraries).Methods("GET")
    api.HandleFunc("/itineraries/{id}", handlers.GetItinerary).Methods("GET")
    api.HandleFunc("/itineraries/{id}", handlers.UpdateItinerary).Methods("PUT")
    api.HandleFunc("/itineraries/{id}", handlers.DeleteItinerary).Methods("DELETE")
    api.HandleFunc("/itineraries/{id}/generate-pdf", handlers.GeneratePDF).Methods("POST")

    return r
}