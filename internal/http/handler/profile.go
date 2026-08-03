package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/your-org/ranked-dating-api/internal/domain/profile"
	appmiddleware "github.com/your-org/ranked-dating-api/internal/http/middleware"
	"github.com/your-org/ranked-dating-api/internal/http/response"
)

type ProfileService interface {
	Get(context.Context, uuid.UUID) (profile.Profile, error)
	Upsert(context.Context, profile.UpsertInput) (profile.Profile, error)
	AddPhoto(context.Context, profile.AddPhotoInput) (profile.Photo, error)
	DeletePhoto(context.Context, uuid.UUID, uuid.UUID) error
	GetPreferences(context.Context, uuid.UUID) (profile.Preferences, error)
	UpsertPreferences(context.Context, profile.UpsertPreferencesInput) (profile.Preferences, error)
}

type ProfileHandler struct {
	service ProfileService
}

func NewProfileHandler(service ProfileService) *ProfileHandler {
	return &ProfileHandler{service: service}
}

type upsertProfileRequest struct {
	DisplayName string   `json:"display_name" binding:"required,min=2,max=60"`
	BirthDate   string   `json:"birth_date" binding:"required"`
	Gender      string   `json:"gender" binding:"required,max=50"`
	LookingFor  []string `json:"looking_for" binding:"max=10"`
	Bio         *string  `json:"bio"`
	ZodiacSign  *string  `json:"zodiac_sign"`
	Occupation  *string  `json:"occupation"`
	Education   *string  `json:"education"`
	FreeTime    *string  `json:"free_time"`
	City        *string  `json:"city"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
}

type addPhotoRequest struct {
	StoragePath string `json:"storage_path" binding:"required,max=500"`
	Position    int16  `json:"position" binding:"required,min=1,max=6"`
}

type upsertPreferencesRequest struct {
	InterestedIn      []string `json:"interested_in" binding:"max=10"`
	MinimumAge        int16    `json:"minimum_age" binding:"required,min=18,max=120"`
	MaximumAge        int16    `json:"maximum_age" binding:"required,min=18,max=120"`
	MaximumDistanceKm int16    `json:"maximum_distance_km" binding:"required,min=1,max=500"`
}

type profileResponse struct {
	UserID            uuid.UUID       `json:"user_id"`
	DisplayName       string          `json:"display_name"`
	BirthDate         string          `json:"birth_date"`
	Gender            string          `json:"gender"`
	LookingFor        []string        `json:"looking_for"`
	Bio               *string         `json:"bio"`
	ZodiacSign        *string         `json:"zodiac_sign"`
	Occupation        *string         `json:"occupation"`
	Education         *string         `json:"education"`
	FreeTime          *string         `json:"free_time"`
	City              *string         `json:"city"`
	Latitude          *float64        `json:"latitude"`
	Longitude         *float64        `json:"longitude"`
	ProfileCompletion int16           `json:"profile_completion"`
	Status            string          `json:"status"`
	Photos            []photoResponse `json:"photos"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type photoResponse struct {
	ID               uuid.UUID `json:"id"`
	StoragePath      string    `json:"storage_path"`
	Position         int16     `json:"position"`
	ModerationStatus string    `json:"moderation_status"`
	CreatedAt        time.Time `json:"created_at"`
}

type preferencesResponse struct {
	InterestedIn      []string  `json:"interested_in"`
	MinimumAge        int16     `json:"minimum_age"`
	MaximumAge        int16     `json:"maximum_age"`
	MaximumDistanceKm int16     `json:"maximum_distance_km"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (h *ProfileHandler) Get(c *gin.Context) {
	userID, ok := appmiddleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Usuário não autenticado.", nil)
		return
	}

	p, err := h.service.Get(c.Request.Context(), userID)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, mapProfileResponse(p))
}

func (h *ProfileHandler) Upsert(c *gin.Context) {
	userID, ok := appmiddleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Usuário não autenticado.", nil)
		return
	}

	var req upsertProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Os dados enviados são inválidos.", map[string]any{"cause": err.Error()})
		return
	}
	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_birth_date", "birth_date deve usar o formato AAAA-MM-DD.", nil)
		return
	}

	p, err := h.service.Upsert(c.Request.Context(), profile.UpsertInput{
		UserID:      userID,
		DisplayName: req.DisplayName,
		BirthDate:   birthDate,
		Gender:      req.Gender,
		LookingFor:  req.LookingFor,
		Bio:         req.Bio,
		ZodiacSign:  req.ZodiacSign,
		Occupation:  req.Occupation,
		Education:   req.Education,
		FreeTime:    req.FreeTime,
		City:        req.City,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
	})
	if err != nil {
		handleDomainError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, mapProfileResponse(p))
}

func (h *ProfileHandler) AddPhoto(c *gin.Context) {
	userID, ok := appmiddleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Usuário não autenticado.", nil)
		return
	}
	var req addPhotoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Os dados da foto são inválidos.", map[string]any{"cause": err.Error()})
		return
	}
	photo, err := h.service.AddPhoto(c.Request.Context(), profile.AddPhotoInput{
		UserID: userID, StoragePath: req.StoragePath, Position: req.Position,
	})
	if err != nil {
		handleDomainError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, mapPhotoResponse(photo))
}

func (h *ProfileHandler) DeletePhoto(c *gin.Context) {
	userID, ok := appmiddleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Usuário não autenticado.", nil)
		return
	}
	photoID, err := uuid.Parse(c.Param("photoID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_photo_id", "Identificador da foto inválido.", nil)
		return
	}
	if err := h.service.DeletePhoto(c.Request.Context(), userID, photoID); err != nil {
		handleDomainError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ProfileHandler) GetPreferences(c *gin.Context) {
	userID, ok := appmiddleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Usuário não autenticado.", nil)
		return
	}
	preferences, err := h.service.GetPreferences(c.Request.Context(), userID)
	if err != nil {
		handleDomainError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, mapPreferencesResponse(preferences))
}

func (h *ProfileHandler) UpsertPreferences(c *gin.Context) {
	userID, ok := appmiddleware.UserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Usuário não autenticado.", nil)
		return
	}
	var req upsertPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "As preferências são inválidas.", map[string]any{"cause": err.Error()})
		return
	}
	preferences, err := h.service.UpsertPreferences(c.Request.Context(), profile.UpsertPreferencesInput{
		UserID: userID, InterestedIn: req.InterestedIn, MinimumAge: req.MinimumAge,
		MaximumAge: req.MaximumAge, MaximumDistanceKm: req.MaximumDistanceKm,
	})
	if err != nil {
		handleDomainError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, mapPreferencesResponse(preferences))
}

func handleDomainError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, profile.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not_found", "Recurso não encontrado.", nil)
	case errors.Is(err, profile.ErrConflict):
		response.Error(c, http.StatusConflict, "conflict", "O recurso entra em conflito com dados existentes.", nil)
	case errors.Is(err, profile.ErrUnderage):
		response.Error(c, http.StatusUnprocessableEntity, "underage", "É necessário ter pelo menos 18 anos.", nil)
	case errors.Is(err, profile.ErrInvalid):
		response.Error(c, http.StatusUnprocessableEntity, "invalid_data", err.Error(), nil)
	default:
		response.Internal(c)
	}
}

func mapProfileResponse(p profile.Profile) profileResponse {
	photos := make([]photoResponse, 0, len(p.Photos))
	for _, photo := range p.Photos {
		photos = append(photos, mapPhotoResponse(photo))
	}
	return profileResponse{
		UserID: p.UserID, DisplayName: p.DisplayName, BirthDate: p.BirthDate.Format("2006-01-02"),
		Gender: p.Gender, LookingFor: p.LookingFor, Bio: p.Bio, ZodiacSign: p.ZodiacSign,
		Occupation: p.Occupation, Education: p.Education, FreeTime: p.FreeTime, City: p.City,
		Latitude: p.Latitude, Longitude: p.Longitude, ProfileCompletion: p.ProfileCompletion,
		Status: p.Status, Photos: photos, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func mapPhotoResponse(p profile.Photo) photoResponse {
	return photoResponse{ID: p.ID, StoragePath: p.StoragePath, Position: p.Position, ModerationStatus: p.ModerationStatus, CreatedAt: p.CreatedAt}
}

func mapPreferencesResponse(p profile.Preferences) preferencesResponse {
	return preferencesResponse{InterestedIn: p.InterestedIn, MinimumAge: p.MinimumAge, MaximumAge: p.MaximumAge, MaximumDistanceKm: p.MaximumDistanceKm, UpdatedAt: p.UpdatedAt}
}
