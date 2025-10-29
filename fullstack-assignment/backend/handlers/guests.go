package handlers

import (
	"database/sql"
	"encoding/json"
	"event-guest-manager/db"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type GuestHandler struct {
	db *sql.DB
}

func NewGuestHandler(database *sql.DB) *GuestHandler {
	return &GuestHandler{db: database}
}

type CreateGuestRequest struct {
	Name                  string `json:"name"`
	Email                 string `json:"email"`
	Phone                 string `json:"phone"`
	Status                string `json:"status"`
	Notes                 *string `json:"notes,omitempty"`
	EventID               int `json:"event_id,omitempty"`
	PlusOnes              int `json:"plus_ones,omitempty"`
	DietaryRestrictions   *string `json:"dietary_restrictions,omitempty"`
}


type UpdateGuestRequest struct {
	Name   string `json:"name,omitempty"`
	Email  string `json:"email,omitempty"`
	Phone  string `json:"phone,omitempty"`
	Status string `json:"status,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type EventDetailsResponse struct {
	Title       string `json:"title"`
	Date        string `json:"date"`
	Time        string `json:"time"`
	Location    string `json:"location"`
	Description string `json:"description"`
}

// GetGuests handles GET /api/guests
func (h *GuestHandler) GetGuests(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")

	guests, err := db.GetAllGuests(h.db, statusFilter)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch guests")
		return
	}

	if guests == nil {
		guests = []db.Guest{}
	}

	respondWithJSON(w, http.StatusOK, guests)
}

// GetGuest handles GET /api/guests/:id
func (h *GuestHandler) GetGuest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid guest ID")
		return
	}

	guest, err := db.GetGuestByID(h.db, id)
	if err != nil {
		if err.Error() == "guest not found" {
			respondWithError(w, http.StatusNotFound, "Guest not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to fetch guest")
		return
	}

	respondWithJSON(w, http.StatusOK, guest)
}

// CreateGuest handles POST /api/guests
// CreateGuest handles POST /api/guests
func (h *GuestHandler) CreateGuest(w http.ResponseWriter, r *http.Request) {
	var req CreateGuestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Name is required")
		return
	}

	if req.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required")
		return
	}

	if req.Status == "" {
		req.Status = "pending"
	}

	if req.Status != "pending" && req.Status != "attending" && req.Status != "declined" {
		respondWithError(w, http.StatusBadRequest, "Status must be pending, attending, or declined")
		return
	}

	// Default event_id to 1 if not provided
	if req.EventID == 0 {
		req.EventID = 1
	}

	guest, err := db.CreateGuest(h.db, req.Name, req.Email, req.Phone, req.Status, 
		req.Notes, req.EventID, req.PlusOnes, req.DietaryRestrictions)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create guest")
		return
	}

	respondWithJSON(w, http.StatusCreated, guest)
}


// UpdateGuest handles PUT /api/guests/:id
func (h *GuestHandler) UpdateGuest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid guest ID")
		return
	}

	var req UpdateGuestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Status != "" && req.Status != "pending" && req.Status != "attending" && req.Status != "declined" {
		respondWithError(w, http.StatusBadRequest, "Status must be pending, attending, or declined")
		return
	}

	guest, err := db.UpdateGuest(h.db, id, req.Name, req.Email, req.Phone, req.Status)
	if err != nil {
		if err.Error() == "guest not found" {
			respondWithError(w, http.StatusNotFound, "Guest not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to update guest")
		return
	}

	respondWithJSON(w, http.StatusOK, guest)
}

// DeleteGuest handles DELETE /api/guests/:id
func (h *GuestHandler) DeleteGuest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid guest ID")
		return
	}

	err = db.DeleteGuest(h.db, id)
	if err != nil {
		if err.Error() == "guest not found" {
			respondWithError(w, http.StatusNotFound, "Guest not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to delete guest")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetEventDetails handles GET /api/event
func (h *GuestHandler) GetEventDetails(w http.ResponseWriter, r *http.Request) {
	eventDetails := EventDetailsResponse{
		Title:       "Our Amazing Event",
		Date:        "2025-11-15",
		Time:        "18:00",
		Location:    "Grand Ballroom, Downtown Convention Center",
		Description: "Join us for an unforgettable evening of celebration, networking, and creating lasting memories! We look forward to seeing you there.",
	}

	respondWithJSON(w, http.StatusOK, eventDetails)
}

// Helper functions

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Failed to encode response"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, ErrorResponse{Error: message})
}
