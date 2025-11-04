package services

import (
    "errors"
    "sync"
    "task/internal/models"
)

var (
    store = make(map[string]models.Itinerary)
    mu    sync.RWMutex
)

// Save or update itinerary
func SaveItinerary(it models.Itinerary) {
    mu.Lock()
    defer mu.Unlock()
    store[it.ID] = it
}

// Get by ID
func GetItineraryByID(id string) (models.Itinerary, error) {
    mu.RLock()
    defer mu.RUnlock()
    it, ok := store[id]
    if !ok {
        return models.Itinerary{}, errors.New("not found")
    }
    return it, nil
}

// Delete by ID
func DeleteItineraryByID(id string) error {
    mu.Lock()
    defer mu.Unlock()
    if _, ok := store[id]; !ok {
        return errors.New("not found")
    }
    delete(store, id)
    return nil
}

// List all or by user
func ListItinerariesByUser(userID string) []models.Itinerary {
    mu.RLock()
    defer mu.RUnlock()
    res := []models.Itinerary{}
    for _, it := range store {
        if userID == "" || it.UserID == userID {
            res = append(res, it)
        }
    }
    return res
}