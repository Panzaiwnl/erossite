package profile

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (Profile, error) {
	p, err := s.repo.Get(ctx, userID)
	if err != nil {
		return Profile{}, err
	}
	photos, err := s.repo.ListPhotos(ctx, userID)
	if err != nil {
		return Profile{}, err
	}
	p.Photos = photos
	return p, nil
}

func (s *Service) Upsert(ctx context.Context, input UpsertInput) (Profile, error) {
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Gender = strings.TrimSpace(input.Gender)
	input.LookingFor = cleanStrings(input.LookingFor)
	input.Bio = cleanOptional(input.Bio)
	input.ZodiacSign = cleanOptional(input.ZodiacSign)
	input.Occupation = cleanOptional(input.Occupation)
	input.Education = cleanOptional(input.Education)
	input.FreeTime = cleanOptional(input.FreeTime)
	input.City = cleanOptional(input.City)

	if len(input.DisplayName) < 2 || len(input.DisplayName) > 60 || input.Gender == "" || len(input.Gender) > 50 {
		return Profile{}, fmt.Errorf("%w: invalid name or gender", ErrInvalid)
	}
	if len(input.LookingFor) > 10 {
		return Profile{}, fmt.Errorf("%w: looking_for accepts at most 10 values", ErrInvalid)
	}
	if exceeds(input.Bio, 500) || exceeds(input.ZodiacSign, 20) || exceeds(input.Occupation, 120) ||
		exceeds(input.Education, 160) || exceeds(input.FreeTime, 300) || exceeds(input.City, 120) {
		return Profile{}, fmt.Errorf("%w: one or more text fields exceed the allowed length", ErrInvalid)
	}
	if input.Latitude != nil && (*input.Latitude < -90 || *input.Latitude > 90) {
		return Profile{}, fmt.Errorf("%w: latitude outside valid range", ErrInvalid)
	}
	if input.Longitude != nil && (*input.Longitude < -180 || *input.Longitude > 180) {
		return Profile{}, fmt.Errorf("%w: longitude outside valid range", ErrInvalid)
	}

	cutoff := s.now().UTC().AddDate(-18, 0, 0)
	if input.BirthDate.After(cutoff) {
		return Profile{}, ErrUnderage
	}
	if input.BirthDate.Before(s.now().UTC().AddDate(-120, 0, 0)) {
		return Profile{}, fmt.Errorf("%w: birth date outside valid range", ErrInvalid)
	}

	return s.repo.Upsert(ctx, input, calculateCompletion(input))
}

func (s *Service) AddPhoto(ctx context.Context, input AddPhotoInput) (Photo, error) {
	input.StoragePath = strings.TrimSpace(input.StoragePath)
	if input.StoragePath == "" || len(input.StoragePath) > 500 || input.Position < 1 || input.Position > 6 {
		return Photo{}, fmt.Errorf("%w: invalid photo metadata", ErrInvalid)
	}
	return s.repo.AddPhoto(ctx, input)
}

func (s *Service) DeletePhoto(ctx context.Context, userID, photoID uuid.UUID) error {
	return s.repo.DeletePhoto(ctx, userID, photoID)
}

func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) (Preferences, error) {
	return s.repo.GetPreferences(ctx, userID)
}

func (s *Service) UpsertPreferences(ctx context.Context, input UpsertPreferencesInput) (Preferences, error) {
	input.InterestedIn = cleanStrings(input.InterestedIn)
	if input.MinimumAge < 18 || input.MaximumAge < input.MinimumAge || input.MaximumAge > 120 {
		return Preferences{}, fmt.Errorf("%w: invalid age range", ErrInvalid)
	}
	if input.MaximumDistanceKm < 1 || input.MaximumDistanceKm > 500 {
		return Preferences{}, fmt.Errorf("%w: invalid distance", ErrInvalid)
	}
	if len(input.InterestedIn) > 10 {
		return Preferences{}, fmt.Errorf("%w: interested_in accepts at most 10 values", ErrInvalid)
	}
	return s.repo.UpsertPreferences(ctx, input)
}

func calculateCompletion(input UpsertInput) int16 {
	completion := int16(30)
	fields := []*string{input.Bio, input.ZodiacSign, input.Occupation, input.Education, input.FreeTime, input.City}
	for _, field := range fields {
		if field != nil && strings.TrimSpace(*field) != "" {
			completion += 10
		}
	}
	if len(input.LookingFor) > 0 {
		completion += 10
	}
	if input.Latitude != nil && input.Longitude != nil {
		completion += 10
	}
	if completion > 100 {
		completion = 100
	}
	return completion
}

func cleanStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || len(value) > 50 {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, value)
	}
	return cleaned
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*value)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func exceeds(value *string, maximum int) bool {
	return value != nil && len([]rune(*value)) > maximum
}
