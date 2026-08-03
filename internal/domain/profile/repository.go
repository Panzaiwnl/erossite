package profile

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Get(ctx context.Context, userID uuid.UUID) (Profile, error)
	Upsert(ctx context.Context, input UpsertInput, completion int16) (Profile, error)
	ListPhotos(ctx context.Context, userID uuid.UUID) ([]Photo, error)
	AddPhoto(ctx context.Context, input AddPhotoInput) (Photo, error)
	DeletePhoto(ctx context.Context, userID, photoID uuid.UUID) error
	GetPreferences(ctx context.Context, userID uuid.UUID) (Preferences, error)
	UpsertPreferences(ctx context.Context, input UpsertPreferencesInput) (Preferences, error)
}
