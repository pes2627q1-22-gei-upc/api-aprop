package event_service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/gencat_client"
	"api-aprop/internal/clients/s3_client"
	"api-aprop/internal/clients/talaia_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/language_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/repositories/event_repository"
	"api-aprop/internal/repositories/preference_repository"
	"api-aprop/internal/repositories/user_repository"
)

type EventService struct {
	eventRepository      event_repository.Repository
	gencatClient         gencat_client.Client
	talaiaClient         talaia_client.Client
	preferenceRepository preference_repository.Repository
	s3Client             s3_client.EventImageUploader
	userRepository       user_repository.Repository
	textModerator        TextModerator
	translationWarmer    TranslationWarmer
}

// textModerationTimeout bounds the automatic check of the text of an event, so it never delays the response much.
const textModerationTimeout = 5 * time.Second

// TextModerator checks the title and the description of the unofficial events for illicit content and stores the
// alert for the moderators (US #306).
type TextModerator interface {
	Moderate(ctx context.Context, id int, title, description string) error
}

// TranslationWarmer enqueues ingested or edited events for asynchronous background translation.
type TranslationWarmer interface {
	WarmEvents(ctx context.Context, events []event_model.Event)
}

func NewEventService(eventRepository event_repository.Repository, preferenceRepository preference_repository.Repository, gencatClient gencat_client.Client, s3Client s3_client.EventImageUploader, talaiaClient talaia_client.Client) *EventService {
	return &EventService{
		eventRepository:      eventRepository,
		preferenceRepository: preferenceRepository,
		gencatClient:         gencatClient,
		talaiaClient:         talaiaClient,
		s3Client:             s3Client,
	}
}

// WithUserRepository sets the user repository used to enrich event detail responses with creator info.
func (s *EventService) WithUserRepository(r user_repository.Repository) *EventService {
	s.userRepository = r
	return s
}

// WithTextModerator checks the text of the unofficial events when they are created or edited (US #306).
func (s *EventService) WithTextModerator(m TextModerator) *EventService {
	s.textModerator = m
	return s
}

// WithTranslationWarmer pre-warms event translations asynchronously on ingestion and unofficial event writes.
func (s *EventService) WithTranslationWarmer(w TranslationWarmer) *EventService {
	s.translationWarmer = w
	return s
}

// warmTranslations enqueues events for asynchronous background translation; it never fails the caller.
func (s *EventService) warmTranslations(ctx context.Context, events []event_model.Event) {
	if s.translationWarmer == nil || len(events) == 0 {
		return
	}
	s.translationWarmer.WarmEvents(ctx, events)
}

// moderateText checks the text of an unofficial event that was just stored. The check only alerts the moderators: a
// failure is logged and never fails the request.
func (s *EventService) moderateText(ctx context.Context, e event_model.Event) {
	if s.textModerator == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			log.Printf("text moderation of event %d panicked: %v", e.ID, r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), textModerationTimeout)
	defer cancel()
	if err := s.textModerator.Moderate(ctx, e.ID, e.Title, e.Description); err != nil {
		log.Printf("text moderation of event %d: %v", e.ID, err)
	}
}

// getEvent loads an event without the creator decoration; internal checks use it.
func (s *EventService) getEvent(id int) (event_model.Event, error) {
	e, err := s.eventRepository.Get(id)
	if errors.Is(err, event_repository.ErrEventNotFound) {
		return event_model.Event{}, fmt.Errorf("%w: %w", ErrEventNotFound, err)
	}
	if err != nil {
		return event_model.Event{}, err
	}
	return e, nil
}

func (s *EventService) GetReceivedRatings(id int) ([]event_model.ReceivedRating, error) {
	_, err := s.getEvent(id)
	if err != nil {
		return []event_model.ReceivedRating{}, err
	}

	ratings, err := s.eventRepository.GetReceivedRatings(id)
	if err != nil {
		return []event_model.ReceivedRating{}, err
	}

	return ratings, nil
}

func (s *EventService) GetEvent(id int) (event_model.Event, error) {
	e, err := s.getEvent(id)
	if err != nil {
		return event_model.Event{}, err
	}
	if !e.IsOfficial && e.Creator.Valid && s.userRepository != nil {
		ctx := context.Background()
		// The creator info is decoration: a failed lookup is logged and leaves the fields null.
		u, uErr := s.userRepository.GetByID(ctx, e.Creator)
		if uErr != nil {
			log.Printf("event %d: creator lookup failed: %v", id, uErr)
		} else {
			displayName := u.Name
			if displayName == "" {
				displayName = u.Username
			}
			if displayName != "" {
				e.CreatorName = &displayName
			}
		}
		e.CreatorReliability = u.Rating
	}
	return e, nil
}

// GetRecommendedEvents returns a paginated slice of active events ranked in SQL for userID using
// UserPreferences (Interès./pes), SignUp category affinity (excluding joined events), and popularity.
func (s *EventService) GetRecommendedEvents(ctx context.Context, userid string, pageSize int, pageNum int) ([]event_model.Event, error) {
	uid, err := user_model.ParseID(userid)
	if err != nil {
		return nil, err
	}
	if pageSize <= 0 || pageNum < 0 {
		return nil, fmt.Errorf("recommended events: %w: pageSize must be > 0 and pageNum >= 0", ErrInvalidFilter)
	}
	// TODO(DP-034): confirm the exact combination formula (UserPreferences + SignUp category boost + popularity)
	// and whether already-enrolled events should be excluded rather than penalized.
	if pageNum > math.MaxInt32/pageSize {
		return []event_model.Event{}, nil
	}

	events, err := s.eventRepository.ListRecommended(ctx, uid, pageSize, pageNum*pageSize)
	if err != nil {
		return nil, err
	}
	if events == nil {
		return []event_model.Event{}, nil
	}
	return events, nil
}

func (s *EventService) ListEvents(params map[string]any) ([]event_model.Event, error) {
	events, err := s.eventRepository.List(params)
	if errors.Is(err, event_repository.ErrInvalidFilter) {
		return nil, fmt.Errorf("%w: %w", ErrInvalidFilter, err)
	}
	return events, err
}

func (s *EventService) SearchEvents(ctx context.Context, query, lang string, pageNum, pageSize int) (event_model.SearchResult, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return event_model.SearchResult{
			Query:    query,
			Total:    0,
			PageNum:  pageNum,
			PageSize: pageSize,
			Events:   []event_model.Event{},
		}, nil
	}
	if !language_model.Valid(lang) {
		lang = language_model.Default
	}
	return s.eventRepository.Search(ctx, trimmed, lang, pageNum, pageSize)
}

func (s *EventService) ListMapEvents(ctx context.Context, filter event_model.MapFilter) ([]event_model.MapEvent, error) {
	if err := validateBoundingBox(filter.MinLat, filter.MaxLat, filter.MinLng, filter.MaxLng); err != nil {
		return nil, err
	}
	if filter.UserID != "" {
		uid, err := user_model.NormalizeID(filter.UserID)
		if err != nil {
			return nil, err
		}
		filter.UserID = uid
	}
	events, err := s.eventRepository.ListMapEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = []event_model.MapEvent{}
	}
	return events, nil
}

func (s *EventService) GetPopularEvents(pageSize int, pageNum int, excludeIDs ...int) ([]event_model.Event, error) {
	events, err := s.eventRepository.GetPopular(pageSize, pageNum, excludeIDs...)
	if errors.Is(err, event_repository.ErrInvalidFilter) {
		return nil, fmt.Errorf("%w: %w", ErrInvalidFilter, err)
	}
	return events, err
}

// CreateUnofficialEvent validates and publishes a user-created unofficial event adhering to rule R5.
func (s *EventService) CreateUnofficialEvent(ctx context.Context, userID string, e event_model.Event) (event_model.Event, error) {
	creatorUUID, err := user_model.ParseID(userID)
	if err != nil {
		return event_model.Event{}, err
	}

	now := time.Now().UTC()
	normalizeUnofficialEvent(&e)
	if err := validateUnofficialEvent(e, &now); err != nil {
		return event_model.Event{}, err
	}

	e.ID = 0
	e.Code = 0
	e.IsOfficial = false
	e.Creator = creatorUUID
	e.DateCreated = &now
	if e.Schedule == "" {
		e.Schedule = formatUnofficialSchedule(e.StartDate, e.EndDate, s.creatorLanguage(ctx, creatorUUID))
	}

	award := &xp_model.Award{Action: "event_created", Points: xp_model.PointsEventCreated}
	ret, err := s.eventRepository.Create(e, false, award)
	if errors.Is(err, event_repository.ErrCategoryNotAllowed) {
		return event_model.Event{}, ErrCategoryNotAllowed
	} else if errors.Is(err, event_repository.ErrCategoryNotFound) {
		return event_model.Event{}, ErrCategoryNotFound
	}
	if err != nil {
		return ret, err
	}
	s.moderateText(ctx, ret)
	s.warmTranslations(ctx, []event_model.Event{ret})
	return ret, nil
}

// UpdateUnofficialEvent replaces the fields of an unofficial event. Only Active events can be modified. The creator
// and the creation date are kept, and rule R5 is checked against the original creation date. The handler checks that
// the requester is the creator.
func (s *EventService) UpdateUnofficialEvent(ctx context.Context, id int, e event_model.Event) (event_model.Event, error) {
	stored, err := s.getEvent(id)
	if err != nil {
		return event_model.Event{}, err
	}
	if stored.IsOfficial || !stored.Creator.Valid {
		return event_model.Event{}, fmt.Errorf("update event %d: %w: official events cannot be modified", id, ErrInvalidEvent)
	}

	state, err := s.eventRepository.GetUnofficialState(ctx, id)
	if errors.Is(err, event_repository.ErrEventNotFound) {
		return event_model.Event{}, fmt.Errorf("%w: %w", ErrEventNotFound, err)
	}
	if err != nil {
		return event_model.Event{}, err
	}
	if state != event_model.UnofficialStateActive {
		return event_model.Event{}, fmt.Errorf("update event %d: %w: state is %s", id, ErrEventNotActive, state)
	}

	normalizeUnofficialEvent(&e)
	if err := validateUnofficialEvent(e, stored.DateCreated); err != nil {
		return event_model.Event{}, err
	}

	e.ID = id
	e.Code = 0
	e.IsOfficial = false
	e.Creator = stored.Creator
	e.DateCreated = stored.DateCreated
	if e.Schedule == "" {
		e.Schedule = formatUnofficialSchedule(e.StartDate, e.EndDate, s.creatorLanguage(ctx, stored.Creator))
	}
	// The image is uploaded with POST /events/{id}/image, so a body without it keeps the current one
	// TODO(DP-026): there is no way to remove the image of an event.
	if e.Images == "" {
		e.Images = stored.Images
	}

	updated, err := s.eventRepository.Update(id, e, false)
	if errors.Is(err, event_repository.ErrEventNotFound) {
		return event_model.Event{}, fmt.Errorf("%w: %w", ErrEventNotFound, err)
	}
	if errors.Is(err, event_repository.ErrCategoryNotAllowed) {
		return event_model.Event{}, fmt.Errorf("%w: %w", ErrCategoryNotAllowed, err)
	}
	if err != nil {
		return event_model.Event{}, err
	}
	s.moderateText(ctx, updated)
	s.warmTranslations(ctx, []event_model.Event{updated})
	return updated, nil
}

// DeleteUnofficialEvent deletes an unofficial event and everything that references it.
// The handler checks that the requester is the creator.
func (s *EventService) DeleteUnofficialEvent(ctx context.Context, id int) error {
	stored, err := s.getEvent(id)
	if err != nil {
		return err
	}
	if stored.IsOfficial || !stored.Creator.Valid {
		return fmt.Errorf("delete event %d: %w: official events cannot be deleted", id, ErrInvalidEvent)
	}

	err = s.eventRepository.Delete(ctx, id)
	if errors.Is(err, event_repository.ErrEventNotFound) {
		return fmt.Errorf("%w: %w", ErrEventNotFound, err)
	}
	return err
}

// CancelUnofficialEvent cancels an Active unofficial event that has not finished yet: its state becomes Cancelled and
// every user signed up to it, except the creator, gets a Cancel·lació notification. The handler checks that the
// requester is the creator.
// TODO(DP-041): finished events cannot be cancelled, and the event stays in the lists and open to sign ups.
func (s *EventService) CancelUnofficialEvent(ctx context.Context, id int) (event_model.Cancellation, error) {
	stored, err := s.getEvent(id)
	if err != nil {
		return event_model.Cancellation{}, err
	}
	if stored.IsOfficial || !stored.Creator.Valid {
		return event_model.Cancellation{}, fmt.Errorf("cancel event %d: %w: official events cannot be cancelled", id, ErrInvalidEvent)
	}
	if eventFinished(stored, time.Now()) {
		return event_model.Cancellation{}, fmt.Errorf("cancel event %d: %w", id, ErrEventFinished)
	}

	state, err := s.eventRepository.GetUnofficialState(ctx, id)
	if errors.Is(err, event_repository.ErrEventNotFound) {
		return event_model.Cancellation{}, fmt.Errorf("%w: %w", ErrEventNotFound, err)
	}
	if err != nil {
		return event_model.Cancellation{}, err
	}
	if state != event_model.UnofficialStateActive {
		return event_model.Cancellation{}, fmt.Errorf("cancel event %d: %w: state is %s", id, ErrEventNotActive, state)
	}

	// The repository checks the state again inside the transaction, in case another request cancelled it meanwhile
	notified, err := s.eventRepository.Cancel(ctx, id)
	switch {
	case errors.Is(err, event_repository.ErrEventNotFound):
		return event_model.Cancellation{}, fmt.Errorf("%w: %w", ErrEventNotFound, err)
	case errors.Is(err, event_repository.ErrEventNotActive):
		return event_model.Cancellation{}, fmt.Errorf("%w: %w", ErrEventNotActive, err)
	case err != nil:
		return event_model.Cancellation{}, err
	}
	return event_model.Cancellation{EventID: id, State: event_model.UnofficialStateCancelled, NotifiedUsers: notified}, nil
}

// eventFinished reports whether the last day of the event (its end date, or its start date when it has none) is
// before today. Dates are compared by calendar day in UTC.
func eventFinished(e event_model.Event, now time.Time) bool {
	if e.Permanent.Valid && e.Permanent.Bool {
		return false
	}

	last := e.EndDate
	if last == nil {
		last = e.StartDate
	}
	return last != nil && day(last.UTC()).Before(day(now.UTC()))
}

// UploadEventImage uploads an event poster to the public bucket of Supabase Storage and stores its URL in the event.
func (s *EventService) UploadEventImage(ctx context.Context, eventID int, filename string, contentType string, reader io.Reader) (string, error) {
	if eventID <= 0 {
		return "", ErrEventNotFound
	}

	// Verify event exists
	_, err := s.eventRepository.Get(eventID)
	if err != nil {
		if errors.Is(err, event_repository.ErrEventNotFound) {
			return "", ErrEventNotFound
		}
		return "", err
	}

	if s.s3Client == nil {
		return "", ErrImageStorageUnavailable
	}

	url, err := s.s3Client.UploadEventImage(ctx, eventID, filename, contentType, reader)
	if err != nil {
		switch {
		case errors.Is(err, s3_client.ErrInvalidContentType):
			return "", ErrInvalidContentType
		case errors.Is(err, s3_client.ErrStorageNotConfigured):
			return "", ErrImageStorageUnavailable
		}
		return "", fmt.Errorf("%w: %v", ErrImageUploadFailed, err)
	}

	if err := s.eventRepository.UpdateImage(ctx, eventID, url); err != nil {
		return "", fmt.Errorf("update event image: %w", err)
	}

	return url, nil
}

// LoadOfficialEvents fetches the most recent events from the gencat open data and stores them.
func (s *EventService) LoadOfficialEvents(ctx context.Context, pageSize int) error {
	i := 1
	total := 0
	end := false
	for !end {
		events, err := s.gencatClient.FetchEvents(ctx, i, pageSize)
		if err != nil {
			return fmt.Errorf("load official events: %w", err)
		}
		if len(events) < pageSize {
			end = true
		}
		stored := make([]event_model.Event, 0, len(events))
		for _, e := range events {
			saved, err := s.eventRepository.CreateOrReplace(e)
			if err != nil {
				log.Printf("store official event %d: %v", e.Code, err)
				continue
			}
			stored = append(stored, saved)
		}
		s.warmTranslations(ctx, stored)

		total += len(events)
		log.Printf("events loaded: %d", total)
		i += 1
	}
	return nil
}

func (s *EventService) LoadAstronomicalEvents(ctx context.Context) error {
	log.Printf("loading talaia events")
	events, err := s.talaiaClient.FetchEvents(ctx, time.Now(), time.Now().AddDate(0, 0, 30))
	if err != nil {
		return fmt.Errorf("error loading talaia events: %v", err)
	}
	for id, event := range events {
		eventid, err := s.eventRepository.CreateAstronomical(id, event)
		if err != nil {
			log.Printf("store official event %s: %v", id, err)
		}
		if eventid > 0 && len(event.Categories) == 2 {
			img, err := s.s3Client.GetGenericImageURL(ctx, event.Categories[1])
			if err != nil {
				log.Printf("get talaia image for event %d: %v", eventid, err)
			} else {
				err := s.eventRepository.UpdateImage(ctx, eventid, img)
				if err != nil {
					log.Printf("store talaia image for event %d: %v", eventid, err)
				}
			}
		}
	}
	return nil
}

func (s *EventService) GetCategories() ([]event_model.Category, error) {
	return s.eventRepository.GetCategories()
}

func (s *EventService) GetCategory(id int) (event_model.Category, error) {
	cat, err := s.eventRepository.GetCategory(id)
	if errors.Is(err, event_repository.ErrCategoryNotFound) {
		return event_model.Category{}, fmt.Errorf("%w: %w", ErrCategoryNotFound, err)
	}
	return cat, err
}

// normalizeUnofficialEvent trims every text and link field (as the form does) and unifies line
// breaks to "\n", so the content checks and the stored text see the same value.
func normalizeUnofficialEvent(e *event_model.Event) {
	for _, f := range []*string{
		&e.Title, &e.Subtitle, &e.Description, &e.Schedule, &e.Tickets, &e.URLnames, &e.Modality,
		&e.Email, &e.Place, &e.PostalCode, &e.Municipality, &e.Region, &e.Address, &e.Phone,
		&e.URL, &e.TicketsURL, &e.RelatedURLs, &e.Images, &e.Videos, &e.ActivityURL,
	} {
		*f = normalizeEventText(*f)
	}
}

// validateUnofficialEvent checks the fields required to publish an unofficial event and rule R5
// against the date the event was created. Text limits match the Flutter form and count Unicode
// code points, so accented Catalan letters count as one character.
// TODO(DP-060): subtitle, municipality, tickets, url, tickets-url, related-urls, url-names,
// email, phone, postal-code, region, images and videos have no maxLength on that form, so they
// are not capped here. Place uses the directions limit because the client shows it in that field.
func validateUnofficialEvent(e event_model.Event, createdAt *time.Time) error {
	if e.Title == "" {
		return ErrInvalidEventTitle
	}
	if err := checkMaxRunes("title", e.Title, event_model.MaxTitleRunes); err != nil {
		return err
	}
	if e.Description == "" {
		return ErrInvalidEventDescription
	}
	if err := checkMaxRunes("description", e.Description, event_model.MaxDescriptionRunes); err != nil {
		return err
	}
	if err := checkMaxRunes("address", e.Address, event_model.MaxAddressRunes); err != nil {
		return err
	}
	if err := checkMaxRunes("place", e.Place, event_model.MaxPlaceRunes); err != nil {
		return err
	}
	if err := checkMaxRunes("schedule", e.Schedule, event_model.MaxScheduleRunes); err != nil {
		return err
	}
	if len(e.Categories) == 0 {
		return ErrInvalidEventCategory
	}
	if len(e.Categories) > event_model.MaxCategories {
		return fmt.Errorf("%w: at most %d categories", ErrTooManyCategories, event_model.MaxCategories)
	}
	if err := validateActivityURL(e.ActivityURL); err != nil {
		return err
	}
	// #299: no markup, control characters or non-http links, whatever the client sends.
	if err := validateUnofficialEventContent(e); err != nil {
		return err
	}

	// R5: dataInici >= dataCreacio. Compared by UTC calendar day so legacy date-only
	// events created for today (00:00:00Z) remain valid and editable.
	if e.StartDate == nil || day(e.StartDate.UTC()).Before(day(createdAt.UTC())) {
		return fmt.Errorf("%w: start date must not be before the creation date", ErrInvalidEventDates)
	}
	// R5: dataFi >= dataInici. Full timestamp comparison matches PostgreSQL CHECK (EndDate >= StartDate).
	if e.EndDate != nil && e.EndDate.Before(*e.StartDate) {
		return fmt.Errorf("%w: end date must not be before start date", ErrInvalidEventDates)
	}

	// Validate coordinates if provided
	if e.Latitude != 0 || e.Longitude != 0 {
		if e.Latitude < -90 || e.Latitude > 90 || e.Longitude < -180 || e.Longitude > 180 {
			return ErrInvalidCoordinates
		}
	}
	return nil
}

func checkMaxRunes(field, value string, max int) error {
	if n := utf8.RuneCountInString(value); n > max {
		return fmt.Errorf("%w: %s cannot exceed %d characters", ErrEventFieldTooLong, field, max)
	}
	return nil
}

// validateActivityURL accepts an empty link. A non-empty one must be http or https with a host,
// the same check as the online-link field of the form.
func validateActivityURL(raw string) error {
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%w: activity-url must be an http or https url", ErrInvalidActivityURL)
	}
	return nil
}

// day returns the date of t without the time of day, the same date the database stores for it.
func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

var (
	madridLocOnce sync.Once
	madridLoc     *time.Location
)

func madridLocation() *time.Location {
	madridLocOnce.Do(func() {
		loc, err := time.LoadLocation("Europe/Madrid")
		if err != nil {
			log.Printf("load Europe/Madrid timezone: %v", err)
			madridLoc = time.UTC
			return
		}
		madridLoc = loc
	})
	return madridLoc
}

// creatorLanguage resolves the creator's preferred language from Settings, falling back to
// language_model.Default when the user repository is not wired or the lookup fails.
// TODO(DP-070): events have no source language column; fallback schedules use the creator's
// settings language while TranslationService still assumes Catalan as the source language.
func (s *EventService) creatorLanguage(ctx context.Context, creatorUUID pgtype.UUID) string {
	if s.userRepository == nil || !creatorUUID.Valid {
		return language_model.Default
	}
	u, err := s.userRepository.GetByID(ctx, creatorUUID)
	if err != nil {
		log.Printf("resolve creator language: get user %s: %v", creatorUUID, err)
		return language_model.Default
	}
	if u.Settings <= 0 {
		return language_model.Default
	}
	settings, err := s.userRepository.GetSettings(ctx, u.Settings)
	if err != nil {
		log.Printf("resolve creator language: get settings %d: %v", u.Settings, err)
		return language_model.Default
	}
	if !language_model.Valid(settings.Language) {
		return language_model.Default
	}
	return settings.Language
}

// formatUnofficialSchedule builds a human-readable fallback schedule string for an
// unofficial event when the client does not provide one, formatted in Europe/Madrid time
// using the given language (ca, es or en; defaulting to Catalan). Equal start/end timestamps
// (or timestamps in the same local minute) are formatted as a single start time rather than
// a degenerate "De X a X" range.
// TODO(DP-070): confirm whether fallback schedules should be localized using the creator's
// settings language, kept language-neutral (numeric), or stored alongside an explicit event
// source language.
func formatUnofficialSchedule(start, end *time.Time, lang string) string {
	if start == nil {
		return ""
	}
	loc := madridLocation()
	startLocal := start.In(loc)
	startTime := startLocal.Format("15:04")
	if end == nil || !end.After(*start) {
		return formatSingleTimeSchedule(startTime, lang)
	}
	endLocal := end.In(loc)
	sy, sm, sd := startLocal.Date()
	ey, em, ed := endLocal.Date()
	endTime := endLocal.Format("15:04")
	if sy == ey && sm == em && sd == ed {
		if startTime == endTime {
			return formatSingleTimeSchedule(startTime, lang)
		}
		return formatSameDaySchedule(startTime, endTime, lang)
	}
	return formatMultiDaySchedule(
		startLocal.Format("02/01/2006"),
		startTime,
		endLocal.Format("02/01/2006"),
		endTime,
		lang,
	)
}

func formatSingleTimeSchedule(startTime, lang string) string {
	switch lang {
	case language_model.Spanish:
		return fmt.Sprintf("A las %s", startTime)
	case language_model.English:
		return fmt.Sprintf("At %s", startTime)
	default:
		return fmt.Sprintf("A les %s", startTime)
	}
}

func formatSameDaySchedule(startTime, endTime, lang string) string {
	switch lang {
	case language_model.Spanish:
		return fmt.Sprintf("De %s a %s", startTime, endTime)
	case language_model.English:
		return fmt.Sprintf("From %s to %s", startTime, endTime)
	default:
		return fmt.Sprintf("De %s a %s", startTime, endTime)
	}
}

func formatMultiDaySchedule(startDate, startTime, endDate, endTime, lang string) string {
	switch lang {
	case language_model.Spanish:
		return fmt.Sprintf("Desde el %s a las %s hasta el %s a las %s", startDate, startTime, endDate, endTime)
	case language_model.English:
		return fmt.Sprintf("From %s at %s to %s at %s", startDate, startTime, endDate, endTime)
	default:
		return fmt.Sprintf("Des del dia %s a les %s fins el %s a les %s", startDate, startTime, endDate, endTime)
	}
}

func validateBoundingBox(minLat, maxLat, minLng, maxLng float32) error {
	if math.IsNaN(float64(minLat)) || math.IsNaN(float64(maxLat)) || math.IsNaN(float64(minLng)) || math.IsNaN(float64(maxLng)) {
		return fmt.Errorf("%w: coordinates must not be NaN", ErrInvalidBoundingBox)
	}
	if minLat < -90 || maxLat > 90 || minLat > maxLat {
		return fmt.Errorf("%w: latitude range [%v, %v] must be within [-90, 90]", ErrInvalidBoundingBox, minLat, maxLat)
	}
	if minLng < -180 || maxLng > 180 || minLng > maxLng {
		return fmt.Errorf("%w: longitude range [%v, %v] must be within [-180, 180]", ErrInvalidBoundingBox, minLng, maxLng)
	}
	return nil
}
