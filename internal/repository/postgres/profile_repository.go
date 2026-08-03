package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/your-org/ranked-dating-api/internal/database/sqlc"
	"github.com/your-org/ranked-dating-api/internal/domain/profile"
)

type ProfileRepository struct {
	queries *sqlc.Queries
}

func NewProfileRepository(queries *sqlc.Queries) *ProfileRepository {
	return &ProfileRepository{queries: queries}
}

func (r *ProfileRepository) Get(ctx context.Context, userID uuid.UUID) (profile.Profile, error) {
	row, err := r.queries.GetProfile(ctx, userID)
	if err != nil {
		return profile.Profile{}, mapError(err)
	}
	return mapProfile(row), nil
}

func (r *ProfileRepository) Upsert(ctx context.Context, input profile.UpsertInput, completion int16) (profile.Profile, error) {
	row, err := r.queries.UpsertProfile(ctx, sqlc.UpsertProfileParams{
		UserID:            input.UserID,
		DisplayName:       input.DisplayName,
		BirthDate:         input.BirthDate,
		Gender:            input.Gender,
		LookingFor:        input.LookingFor,
		Bio:               input.Bio,
		ZodiacSign:        input.ZodiacSign,
		Occupation:        input.Occupation,
		Education:         input.Education,
		FreeTime:          input.FreeTime,
		City:              input.City,
		Latitude:          input.Latitude,
		Longitude:         input.Longitude,
		ProfileCompletion: completion,
	})
	if err != nil {
		return profile.Profile{}, mapError(err)
	}
	return mapProfile(row), nil
}

func (r *ProfileRepository) ListPhotos(ctx context.Context, userID uuid.UUID) ([]profile.Photo, error) {
	rows, err := r.queries.ListProfilePhotos(ctx, userID)
	if err != nil {
		return nil, mapError(err)
	}
	photos := make([]profile.Photo, 0, len(rows))
	for _, row := range rows {
		photos = append(photos, mapPhoto(row))
	}
	return photos, nil
}

func (r *ProfileRepository) AddPhoto(ctx context.Context, input profile.AddPhotoInput) (profile.Photo, error) {
	row, err := r.queries.CreateProfilePhoto(ctx, sqlc.CreateProfilePhotoParams{
		UserID:      input.UserID,
		StoragePath: input.StoragePath,
		Position:    input.Position,
	})
	if err != nil {
		return profile.Photo{}, mapError(err)
	}
	return mapPhoto(row), nil
}

func (r *ProfileRepository) DeletePhoto(ctx context.Context, userID, photoID uuid.UUID) error {
	rows, err := r.queries.DeleteProfilePhoto(ctx, sqlc.DeleteProfilePhotoParams{ID: photoID, UserID: userID})
	if err != nil {
		return mapError(err)
	}
	if rows == 0 {
		return profile.ErrNotFound
	}
	return nil
}

func (r *ProfileRepository) GetPreferences(ctx context.Context, userID uuid.UUID) (profile.Preferences, error) {
	row, err := r.queries.GetPreferences(ctx, userID)
	if err != nil {
		return profile.Preferences{}, mapError(err)
	}
	return mapPreferences(row), nil
}

func (r *ProfileRepository) UpsertPreferences(ctx context.Context, input profile.UpsertPreferencesInput) (profile.Preferences, error) {
	row, err := r.queries.UpsertPreferences(ctx, sqlc.UpsertPreferencesParams{
		UserID:            input.UserID,
		InterestedIn:      input.InterestedIn,
		MinimumAge:        input.MinimumAge,
		MaximumAge:        input.MaximumAge,
		MaximumDistanceKm: input.MaximumDistanceKm,
	})
	if err != nil {
		return profile.Preferences{}, mapError(err)
	}
	return mapPreferences(row), nil
}

func mapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return profile.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return profile.ErrConflict
		case "23514", "23503", "22P02", "22001":
			return profile.ErrInvalid
		}
	}
	return err
}

func mapProfile(row sqlc.Profile) profile.Profile {
	return profile.Profile{
		UserID:            row.UserID,
		DisplayName:       row.DisplayName,
		BirthDate:         row.BirthDate,
		Gender:            row.Gender,
		LookingFor:        row.LookingFor,
		Bio:               row.Bio,
		ZodiacSign:        row.ZodiacSign,
		Occupation:        row.Occupation,
		Education:         row.Education,
		FreeTime:          row.FreeTime,
		City:              row.City,
		Latitude:          row.Latitude,
		Longitude:         row.Longitude,
		ProfileCompletion: row.ProfileCompletion,
		Status:            row.Status,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func mapPhoto(row sqlc.ProfilePhoto) profile.Photo {
	return profile.Photo{
		ID:               row.ID,
		UserID:           row.UserID,
		StoragePath:      row.StoragePath,
		Position:         row.Position,
		ModerationStatus: row.ModerationStatus,
		CreatedAt:        row.CreatedAt,
	}
}

func mapPreferences(row sqlc.Preference) profile.Preferences {
	return profile.Preferences{
		UserID:            row.UserID,
		InterestedIn:      row.InterestedIn,
		MinimumAge:        row.MinimumAge,
		MaximumAge:        row.MaximumAge,
		MaximumDistanceKm: row.MaximumDistanceKm,
		UpdatedAt:         row.UpdatedAt,
	}
}
