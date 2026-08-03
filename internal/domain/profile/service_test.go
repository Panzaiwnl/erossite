package profile

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeRepository struct {
	upserted UpsertInput
}

func (f *fakeRepository) Get(context.Context, uuid.UUID) (Profile, error) {
	return Profile{}, ErrNotFound
}
func (f *fakeRepository) Upsert(_ context.Context, input UpsertInput, completion int16) (Profile, error) {
	f.upserted = input
	return Profile{UserID: input.UserID, DisplayName: input.DisplayName, BirthDate: input.BirthDate, ProfileCompletion: completion}, nil
}
func (f *fakeRepository) ListPhotos(context.Context, uuid.UUID) ([]Photo, error) {
	return []Photo{}, nil
}
func (f *fakeRepository) AddPhoto(context.Context, AddPhotoInput) (Photo, error)  { return Photo{}, nil }
func (f *fakeRepository) DeletePhoto(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (f *fakeRepository) GetPreferences(context.Context, uuid.UUID) (Preferences, error) {
	return Preferences{}, ErrNotFound
}
func (f *fakeRepository) UpsertPreferences(_ context.Context, input UpsertPreferencesInput) (Preferences, error) {
	return Preferences{UserID: input.UserID}, nil
}

func TestUpsertRejectsUnderageUser(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	service.now = func() time.Time { return time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC) }

	_, err := service.Upsert(context.Background(), UpsertInput{
		UserID: uuid.New(), DisplayName: "Pedro", Gender: "homem",
		BirthDate: time.Date(2009, 8, 3, 0, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, ErrUnderage) {
		t.Fatalf("expected ErrUnderage, got %v", err)
	}
}

func TestUpsertAcceptsExactlyEighteen(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	service.now = func() time.Time { return time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC) }

	result, err := service.Upsert(context.Background(), UpsertInput{
		UserID: uuid.New(), DisplayName: "Pedro", Gender: "homem",
		BirthDate: time.Date(2008, 8, 2, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ProfileCompletion != 30 {
		t.Fatalf("expected completion 30, got %d", result.ProfileCompletion)
	}
}
