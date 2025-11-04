package main

import (
    "log"
    "net/http"
    "task/internal/routes"
)

func main() {
    r := routes.NewRouter()
    log.Println("Starting Itinerary Builder API on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}