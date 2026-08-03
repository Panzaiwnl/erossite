package profile

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("profile not found")
	ErrConflict = errors.New("resource conflict")
	ErrUnderage = errors.New("user must be at least 18 years old")
	ErrInvalid  = errors.New("invalid profile data")
)

type Profile struct {
	UserID            uuid.UUID
	DisplayName       string
	BirthDate         time.Time
	Gender            string
	LookingFor        []string
	Bio               *string
	ZodiacSign        *string
	Occupation        *string
	Education         *string
	FreeTime          *string
	City              *string
	Latitude          *float64
	Longitude         *float64
	ProfileCompletion int16
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Photos            []Photo
}

type Photo struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	StoragePath      string
	Position         int16
	ModerationStatus string
	CreatedAt        time.Time
}

type Preferences struct {
	UserID            uuid.UUID
	InterestedIn      []string
	MinimumAge        int16
	MaximumAge        int16
	MaximumDistanceKm int16
	UpdatedAt         time.Time
}

type UpsertInput struct {
	UserID      uuid.UUID
	DisplayName string
	BirthDate   time.Time
	Gender      string
	LookingFor  []string
	Bio         *string
	ZodiacSign  *string
	Occupation  *string
	Education   *string
	FreeTime    *string
	City        *string
	Latitude    *float64
	Longitude   *float64
}

type AddPhotoInput struct {
	UserID      uuid.UUID
	StoragePath string
	Position    int16
}

type UpsertPreferencesInput struct {
	UserID            uuid.UUID
	InterestedIn      []string
	MinimumAge        int16
	MaximumAge        int16
	MaximumDistanceKm int16
}
