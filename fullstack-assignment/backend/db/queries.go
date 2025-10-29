package db

import (
	"database/sql"
	"errors"
	"strconv"
	"time"
)

type Guest struct {
	ID                   int        `json:"id"`
	Name                 string     `json:"name"`
	Email                string     `json:"email"`
	Phone                string     `json:"phone"`
	Status               string     `json:"status"`
	CreatedAt            time.Time  `json:"created_at"`
	Notes                *string    `json:"notes,omitempty"`
	EventID              int        `json:"event_id"`
	RsvpDate             *time.Time `json:"rsvp_date,omitempty"`
	PlusOnes             int        `json:"plus_ones"`
	DietaryRestrictions  *string    `json:"dietary_restrictions,omitempty"`
}

type Event struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	EventDate   *time.Time `json:"event_date,omitempty"`
	Location    *string    `json:"location,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// GetAllGuests retrieves all guests from the database
// FIXED BUG #1: Changed sorting from created_at to name for better UX
func GetAllGuests(db *sql.DB, status string) ([]Guest, error) {
	var rows *sql.Rows
	var err error

	if status != "" {
		rows, err = db.Query(`
			SELECT id, name, email, phone, status, created_at, 
				   notes, event_id, rsvp_date, plus_ones, dietary_restrictions
			FROM guests
			WHERE status = $1
			ORDER BY name ASC
		`, status)
	} else {
		rows, err = db.Query(`
			SELECT id, name, email, phone, status, created_at, 
				   notes, event_id, rsvp_date, plus_ones, dietary_restrictions
			FROM guests
			ORDER BY name ASC
		`)
	}

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var guests []Guest
	for rows.Next() {
		var g Guest
		err := rows.Scan(&g.ID, &g.Name, &g.Email, &g.Phone, &g.Status, &g.CreatedAt,
			&g.Notes, &g.EventID, &g.RsvpDate, &g.PlusOnes, &g.DietaryRestrictions)
		if err != nil {
			return nil, err
		}

		guests = append(guests, g)
	}

	return guests, rows.Err()
}

// GetGuestByID retrieves a single guest by ID
func GetGuestByID(db *sql.DB, id int) (*Guest, error) {
	var g Guest
	err := db.QueryRow(`
		SELECT id, name, email, phone, status, created_at, 
			   notes, event_id, rsvp_date, plus_ones, dietary_restrictions
		FROM guests
		WHERE id = $1
	`, id).Scan(&g.ID, &g.Name, &g.Email, &g.Phone, &g.Status, &g.CreatedAt,
		&g.Notes, &g.EventID, &g.RsvpDate, &g.PlusOnes, &g.DietaryRestrictions)

	if err == sql.ErrNoRows {
		return nil, errors.New("guest not found")
	}

	if err != nil {
		return nil, err
	}

	return &g, nil
}

// CreateGuest inserts a new guest into the database
func CreateGuest(db *sql.DB, name, email, phone, status string, notes *string, eventID int, plusOnes int, dietaryRestrictions *string) (*Guest, error) {
	var g Guest
	err := db.QueryRow(`
		INSERT INTO guests (name, email, phone, status, created_at, notes, event_id, rsvp_date, plus_ones, dietary_restrictions)
		VALUES ($1, $2, $3, $4, NOW(), $5, $6, NOW(), $7, $8)
		RETURNING id, name, email, phone, status, created_at, notes, event_id, rsvp_date, plus_ones, dietary_restrictions
	`, name, email, phone, status, notes, eventID, plusOnes, dietaryRestrictions).Scan(
		&g.ID, &g.Name, &g.Email, &g.Phone, &g.Status, &g.CreatedAt,
		&g.Notes, &g.EventID, &g.RsvpDate, &g.PlusOnes, &g.DietaryRestrictions)

	if err != nil {
		return nil, err
	}

	return &g, nil
}

// UpdateGuest updates an existing guest in the database
func UpdateGuest(db *sql.DB, id int, name, email, phone, status string) (*Guest, error) {
	var g Guest

	query := `UPDATE guests SET `
	args := []interface{}{}
	paramCount := 1

	if name != "" {
		query += `name = $` + strconv.Itoa(paramCount) + `, `
		args = append(args, name)
		paramCount++
	}

	if email != "" {
		query += `email = $` + strconv.Itoa(paramCount) + `, `
		args = append(args, email)
		paramCount++
	}

	if phone != "" {
		query += `phone = $` + strconv.Itoa(paramCount) + `, `
		args = append(args, phone)
		paramCount++
	}

	if status != "" {
		query += `status = $` + strconv.Itoa(paramCount) + `, `
		args = append(args, status)
		paramCount++
	}

	if len(args) == 0 {
		return nil, errors.New("no fields to update")
	}

	query = query[:len(query)-2]
	query += ` WHERE id = $` + strconv.Itoa(paramCount) + ` RETURNING id, name, email, phone, status, created_at, notes, event_id, rsvp_date, plus_ones, dietary_restrictions`
	args = append(args, id)

	err := db.QueryRow(query, args...).Scan(&g.ID, &g.Name, &g.Email, &g.Phone, &g.Status, &g.CreatedAt,
		&g.Notes, &g.EventID, &g.RsvpDate, &g.PlusOnes, &g.DietaryRestrictions)

	if err == sql.ErrNoRows {
		return nil, errors.New("guest not found")
	}

	if err != nil {
		return nil, err
	}

	return &g, nil
}

// DeleteGuest removes a guest from the database
func DeleteGuest(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM guests WHERE id = $1", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("guest not found")
	}

	return nil
}

// GetEventByID retrieves an event by ID
func GetEventByID(db *sql.DB, id int) (*Event, error) {
	var e Event
	err := db.QueryRow(`
		SELECT id, title, description, event_date, location, created_at
		FROM events
		WHERE id = $1
	`, id).Scan(&e.ID, &e.Title, &e.Description, &e.EventDate, &e.Location, &e.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("event not found")
	}

	if err != nil {
		return nil, err
	}

	return &e, nil
}

// CreateEvent inserts a new event into the database
func CreateEvent(db *sql.DB, title, description, location string, eventDate *time.Time) (*Event, error) {
	var e Event
	err := db.QueryRow(`
		INSERT INTO events (title, description, location, event_date, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, title, description, event_date, location, created_at
	`, title, description, location, eventDate).Scan(&e.ID, &e.Title, &e.Description, &e.EventDate, &e.Location, &e.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &e, nil
}
