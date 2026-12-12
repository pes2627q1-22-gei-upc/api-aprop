package event_service

import (
	"context"
	"io"

	"api-aprop/internal/models/event_model"
)

// Service defines the business logic operations on events.
type Service interface {
	GetEvent(id int) (event_model.Event, error)
	ListEvents(params map[string]any) ([]event_model.Event, error)
	SearchEvents(ctx context.Context, query, lang string, pageNum, pageSize int) (event_model.SearchResult, error)
	ListMapEvents(ctx context.Context, filter event_model.MapFilter) ([]event_model.MapEvent, error)
	GetRecommendedEvents(ctx context.Context, userid string, pageSize int, pageNum int) ([]event_model.Event, error)
	GetPopularEvents(pageSize int, pageNum int, excludeIDs ...int) ([]event_model.Event, error)
	GetReceivedRatings(id int) ([]event_model.ReceivedRating, error)

	CreateUnofficialEvent(ctx context.Context, userID string, e event_model.Event) (event_model.Event, error)
	UpdateUnofficialEvent(ctx context.Context, id int, e event_model.Event) (event_model.Event, error)
	DeleteUnofficialEvent(ctx context.Context, id int) error
	CancelUnofficialEvent(ctx context.Context, id int) (event_model.Cancellation, error)
	UploadEventImage(ctx context.Context, eventID int, filename string, contentType string, reader io.Reader) (string, error)
	LoadOfficialEvents(ctx context.Context, pageSize int) error
	LoadAstronomicalEvents(ctx context.Context) error
	GetCategories() ([]event_model.Category, error)
	GetCategory(id int) (event_model.Category, error)
}
