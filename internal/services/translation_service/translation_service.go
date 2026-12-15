package translation_service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"api-aprop/internal/clients/translate_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/language_model"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/preference_model"
	"api-aprop/internal/repositories/translation_repository"
)

const (
	// maxEnqueuePerRequest bounds how many uncached events or questions a single HTTP request enqueues
	// for background translation so one large map response cannot starve other users' requests.
	maxEnqueuePerRequest = 50

	// maxNotificationMisses bounds how many distinct notification events or moderation texts are translated per request.
	maxNotificationMisses = 25

	// maxPushNotificationMisses bounds how many distinct notification events or moderation texts are translated per
	// push batch (push_service.BatchSize notifications).
	maxPushNotificationMisses = 100

	// maxTextCacheEntries bounds the in-memory translation cache for free-text moderation notification texts.
	maxTextCacheEntries = 512

	// batchSize splits uncached events into small translation calls so each batch finishes quickly and caches
	// independently even if another batch fails or times out (up to 6 fields per event).
	batchSize = 3

	// questionBatchSize batches uncached interest-test questions (at most 2 texts per question).
	questionBatchSize = 5

	// notificationBatchSize batches uncached notification events (title and schedule, up to 2 texts per event).
	notificationBatchSize = 10

	// maxConcurrentBatches limits how many batches run in parallel for a single synchronous call.
	maxConcurrentBatches = 4

	// maxBGWorkers bounds total concurrent upstream translation calls across all background warming
	// and on-demand async cache-fill jobs.
	maxBGWorkers = 3

	// maxHighQueueSize bounds pending user-triggered async translation jobs.
	maxHighQueueSize = 512

	// maxLowQueueSize bounds pending ingestion pre-warming jobs.
	maxLowQueueSize = 8192

	// bgBackoffBase and bgBackoffMax bound the pause a worker takes after a failed (non-disabled) upstream call;
	// it doubles on each consecutive failure and resets on success.
	bgBackoffBase = time.Second
	bgBackoffMax  = 30 * time.Second

	// maxBGFailuresBeforeDrop drops the pending low-priority queue after this many consecutive failed batches
	// on one worker, so a down translator does not churn through thousands of pre-warming jobs.
	maxBGFailuresBeforeDrop = 5
)

// bgSleep pauses a worker during backoff (a variable so tests can avoid wall-clock waits).
var bgSleep = time.Sleep

// translateTimeout bounds synchronous single-event and notification translation round trips (a variable so tests can shorten it).
// TODO(DP-068): 2s sync budget for TranslateEvent/TranslateNotifications; list, map and interest-test endpoints
// return cached translations immediately without blocking on the upstream translator and fill misses asynchronously.
var translateTimeout = 2 * time.Second

// bgTranslateTimeout bounds each asynchronous background batch translation and cache write.
var bgTranslateTimeout = 30 * time.Second

// pushTranslateTimeout bounds the translation of a batch of notifications before they are pushed (TODO(DP-071)): the
// push is sent in the background, so it can wait longer than a request, but the batch is claimed in a transaction.
var pushTranslateTimeout = 10 * time.Second

// TODO(DP-061): in-memory cache of the translated Administracio notification texts (lost on restart, emptied at 512 entries).
type textCacheKey struct {
	lang string
	hash string
}

type bgJobKind uint8

const (
	bgKindEvent bgJobKind = iota + 1
	bgKindQuestion
)

type bgKey struct {
	lang    string
	eventID int
	kind    bgJobKind
}

type bgState uint8

const (
	bgStateLow bgState = iota + 1
	bgStateHigh
	bgStateRunning
)

type bgEntry struct {
	state bgState
	gen   uint64
}

type bgJob struct {
	key      bgKey
	gen      uint64
	event    event_model.Event
	question preference_model.TestQuestion
}

// TODO(DP-043): translates title, subtitle, description, schedule, tickets and url-names with no cache expiry; see the DP for the assumptions.
type TranslationService struct {
	repository  translation_repository.Repository
	client      translate_client.Client
	textCacheMu sync.RWMutex
	textCache   map[textCacheKey]string

	bgMu        sync.Mutex
	bgHighQueue []bgJob
	bgLowQueue  []bgJob
	bgInFlight  map[bgKey]bgEntry
	bgGen       uint64
	bgWorkers   int
	bgWG        sync.WaitGroup

	// saveMu serializes cache writes so a 2-field question or title-only notification
	// cannot replace a fuller event translation that landed in the same window.
	saveMu sync.Mutex
}

var _ Service = (*TranslationService)(nil)

func NewTranslationService(repository translation_repository.Repository, client translate_client.Client) *TranslationService {
	return &TranslationService{
		repository: repository,
		client:     client,
		textCache:  make(map[textCacheKey]string),
		bgInFlight: make(map[bgKey]bgEntry),
	}
}

func (s *TranslationService) UserLanguage(ctx context.Context, userID string) (string, error) {
	return s.repository.GetUserLanguage(ctx, userID)
}

// TranslateEvent translates a single event into lang: cached rows return immediately; cache misses attempt a short
// synchronous translation (translateTimeout) and, on timeout, fall back to partial cache or Catalan while enqueueing
// a background job to populate the cache.
func (s *TranslationService) TranslateEvent(ctx context.Context, lang string, e event_model.Event) event_model.Event {
	if !needsTranslation(lang) || !hasTranslatableEventText(&e) {
		return e
	}

	cached := s.loadCachedTranslations(ctx, lang, []int{e.ID}, "could not read the cached translations")
	hash := sourceHash(&e)
	var partial *translation_repository.Translation
	if t, ok := cached[e.ID]; ok {
		if t.SourceHash == hash {
			applyFullTranslation(&e, t)
			return e
		}
		if p, ok := cachedPartial(&e, t); ok {
			partial = &p
		}
	}

	orig := copyTranslatableEvent(&e)
	tctx, cancel := context.WithTimeout(ctx, translateTimeout)
	defer cancel()

	upgraded := make([]bool, 1)
	err := s.translateBatch(tctx, ctx, lang, []*event_model.Event{&e}, upgraded)
	if upgraded[0] {
		return e
	}
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		s.enqueueEvents(lang, []event_model.Event{orig}, true)
	}
	if partial != nil {
		applyPartialTranslation(&e, *partial)
	}
	return e
}

func (s *TranslationService) TranslateEvents(ctx context.Context, lang string, events []event_model.Event) []event_model.Event {
	if !needsTranslation(lang) || len(events) == 0 {
		return events
	}
	out := make([]event_model.Event, len(events))
	copy(out, events)
	ptrs := make([]*event_model.Event, len(out))
	for i := range out {
		ptrs[i] = &out[i]
	}
	s.translateCachedAndEnqueue(ctx, lang, ptrs)
	return out
}

func (s *TranslationService) TranslateMapEvents(ctx context.Context, lang string, events []event_model.MapEvent) []event_model.MapEvent {
	if !needsTranslation(lang) || len(events) == 0 {
		return events
	}
	out := make([]event_model.MapEvent, len(events))
	copy(out, events)
	ptrs := make([]*event_model.Event, len(out))
	for i := range out {
		ptrs[i] = &out[i].Event
	}
	s.translateCachedAndEnqueue(ctx, lang, ptrs)
	return out
}

// WarmEvents enqueues uncached or stale events for asynchronous background translation into all
// non-default supported languages. It never blocks waiting for the upstream translator.
func (s *TranslationService) WarmEvents(ctx context.Context, events []event_model.Event) {
	if s.client == nil || len(events) == 0 {
		return
	}
	translatable := make([]event_model.Event, 0, len(events))
	for i := range events {
		if events[i].ID <= 0 || !hasTranslatableEventText(&events[i]) {
			continue
		}
		translatable = append(translatable, copyTranslatableEvent(&events[i]))
	}
	if len(translatable) == 0 {
		return
	}

	langs := language_model.TargetLanguages()
	if len(translatable) == 1 {
		for _, lang := range langs {
			s.enqueueEvents(lang, translatable, false)
		}
		return
	}

	ids := make([]int, len(translatable))
	for i, e := range translatable {
		ids[i] = e.ID
	}
	for _, lang := range langs {
		cached := s.loadCachedTranslations(ctx, lang, ids, "could not read cached translations before warming")
		var misses []event_model.Event
		for i := range translatable {
			e := &translatable[i]
			if t, ok := cached[e.ID]; ok && t.SourceHash == sourceHash(e) {
				continue
			}
			misses = append(misses, *e)
		}
		if len(misses) > 0 {
			s.enqueueEvents(lang, misses, false)
		}
	}
}

// waitBackground blocks until all currently running background translation workers have drained and exited.
func (s *TranslationService) waitBackground() {
	s.bgWG.Wait()
}

// TranslateTestQuestions returns cached translations of interest-test questions immediately and enqueues
// misses for asynchronous background translation without blocking the HTTP response.
// TODO(DP-047): cached rows are reused whenever translated title/description are present without verifying
// the full 6-field SourceHash (TestQuestion only carries title and description); misses cache a 2-field hash
// that GET /events/{id} later upgrades if the event has additional fields.
func (s *TranslationService) TranslateTestQuestions(ctx context.Context, lang string, questions []preference_model.TestQuestion) []preference_model.TestQuestion {
	if !needsTranslation(lang) || len(questions) == 0 {
		return questions
	}
	out := make([]preference_model.TestQuestion, len(questions))
	copy(out, questions)

	ids := make([]int, len(out))
	for i, q := range out {
		ids[i] = q.EventID
	}
	cached := s.loadCachedTranslations(ctx, lang, ids, "could not read the cached translations for test questions")

	var misses []preference_model.TestQuestion
	for i := range out {
		q := &out[i]
		if strings.TrimSpace(q.Title) == "" && strings.TrimSpace(q.Description) == "" {
			continue
		}
		if t, ok := cached[q.EventID]; ok && hasQuestionTranslation(q, t) {
			if strings.TrimSpace(q.Title) != "" {
				q.Title = t.Title
			}
			if strings.TrimSpace(q.Description) != "" {
				q.Description = t.Description
			}
			continue
		}
		if len(misses) < maxEnqueuePerRequest {
			misses = append(misses, preference_model.TestQuestion{
				EventID:     q.EventID,
				Title:       q.Title,
				Description: q.Description,
			})
		}
	}

	if len(misses) > 0 {
		s.enqueueQuestions(lang, misses, true)
	}
	return out
}

func hasQuestionTranslation(q *preference_model.TestQuestion, t translation_repository.Translation) bool {
	if strings.TrimSpace(q.Title) != "" && strings.TrimSpace(t.Title) == "" {
		return false
	}
	if strings.TrimSpace(q.Description) != "" && strings.TrimSpace(t.Description) == "" {
		return false
	}
	return true
}

func (s *TranslationService) translateQuestionBatch(tctx, saveCtx context.Context, lang string, batch []*preference_model.TestQuestion) error {
	texts := newTextBatch()
	for _, q := range batch {
		texts.add(q.Title)
		texts.add(q.Description)
	}
	lookup, err := s.translateTexts(tctx, lang, texts, "test questions", "questions", len(batch))
	if lookup == nil {
		return err
	}

	for _, q := range batch {
		hash := questionSourceHash(q.Title, q.Description)
		title, okTitle := lookup(q.Title)
		desc, okDesc := lookup(q.Description)
		q.Title = title
		q.Description = desc
		if !okTitle || !okDesc {
			slog.Warn("upstream translator returned blank text for test question; skipping cache", "event", q.EventID, "lang", lang)
			continue
		}
		if err := s.saveTranslation(saveCtx, lang, q.EventID, translation_repository.Translation{
			Title:       q.Title,
			Description: q.Description,
			SourceHash:  hash,
		}, true); err != nil {
			slog.Warn("could not cache the translation of the test question", "event", q.EventID, "lang", lang, "error", err)
		}
	}
	return nil
}

type notificationEventMiss struct {
	eventID int
	// title and schedule are the original texts; needTitle and needSchedule say which ones have no cached translation.
	title        string
	schedule     string
	needTitle    bool
	needSchedule bool
	// translatedTitle and translatedSchedule hold the cached or new translations ("" while unknown).
	translatedTitle    string
	translatedSchedule string
	hasRow             bool
}

type notificationTextMiss struct {
	text       string
	hash       string
	translated string
}

// notificationOptions bounds how long and how much a notification translation waits for the upstream translator.
type notificationOptions struct {
	timeout   time.Duration
	maxMisses int
	// enqueueOnTimeout fills the cache in the background with the events that could not be translated in time.
	enqueueOnTimeout bool
}

// TranslateNotifications localizes the notifications of the inbox into lang (Taiga #355, #395): it translates the
// event-title and event-schedule of event-linked notifications (via EventTranslations) and the full text of the
// Administracio moderation notices (free-text reasons, cached in memory by language and source hash), and then writes
// the text of the rest in lang from their action and structured fields (notification_model.Localize). Untranslated
// fields fall back to the original Catalan text. It waits at most translateTimeout for the translator (DP-068) and
// fills in the background the events that did not make it in time.
func (s *TranslationService) TranslateNotifications(ctx context.Context, lang string, notifications []notification_model.Notification) []notification_model.Notification {
	return s.localizeNotifications(ctx, lang, notifications, notificationOptions{
		timeout:          translateTimeout,
		maxMisses:        maxNotificationMisses,
		enqueueOnTimeout: true,
	})
}

// TranslateNotificationsForPush localizes the notifications like TranslateNotifications before they are pushed. A push
// is sent in the background, so it waits up to pushTranslateTimeout for every event of the batch, and the translations
// it caches are then read by the inbox (TODO(DP-071)).
func (s *TranslationService) TranslateNotificationsForPush(ctx context.Context, lang string, notifications []notification_model.Notification) []notification_model.Notification {
	return s.localizeNotifications(ctx, lang, notifications, notificationOptions{
		timeout:   pushTranslateTimeout,
		maxMisses: maxPushNotificationMisses,
	})
}

func (s *TranslationService) localizeNotifications(ctx context.Context, lang string, notifications []notification_model.Notification, opts notificationOptions) []notification_model.Notification {
	if len(notifications) == 0 {
		return notifications
	}
	if !language_model.Valid(lang) {
		lang = language_model.Default
	}
	out := make([]notification_model.Notification, len(notifications))
	copy(out, notifications)

	if needsTranslation(lang) {
		tctx, cancel := context.WithTimeout(ctx, opts.timeout)
		s.translateNotificationEvents(ctx, tctx, lang, out, opts)
		s.translateAdminNotificationTexts(tctx, lang, out, opts)
		cancel()
	}
	for i := range out {
		out[i] = notification_model.Localize(lang, out[i])
	}
	return out
}

// translateNotificationEvents translates the title and the schedule of the events of the notifications, reusing the
// cached EventTranslations row of each event (a full event translation, or a partial one cached by a notification).
func (s *TranslationService) translateNotificationEvents(saveCtx, tctx context.Context, lang string, out []notification_model.Notification, opts notificationOptions) {
	seen := make(map[int]*notificationEventMiss)
	var ids []int
	for _, n := range out {
		if !n.Event.Valid || (strings.TrimSpace(n.EventTitle) == "" && strings.TrimSpace(n.EventSchedule) == "") {
			continue
		}
		eventID := int(n.Event.Int32)
		if _, ok := seen[eventID]; !ok {
			seen[eventID] = &notificationEventMiss{eventID: eventID, title: n.EventTitle, schedule: n.EventSchedule}
			ids = append(ids, eventID)
		}
	}
	if len(ids) == 0 {
		return
	}

	cached, cacheErr := s.repository.GetTranslations(saveCtx, lang, ids)
	cacheReadOK := cacheErr == nil
	if cacheErr != nil {
		slog.Warn("could not read the cached translations for notifications", "lang", lang, "error", cacheErr)
		cached = nil
	}

	var misses []*notificationEventMiss
	for _, eventID := range ids {
		m := seen[eventID]
		t, hasRow := cached[eventID]
		m.hasRow = hasRow || !cacheReadOK
		// TODO(DP-047): reuses the cached title and schedule without checking SourceHash on event changes.
		if strings.TrimSpace(t.Title) != "" {
			m.translatedTitle = t.Title
		}
		if strings.TrimSpace(t.Schedule) != "" {
			m.translatedSchedule = t.Schedule
		}
		m.needTitle = strings.TrimSpace(m.title) != "" && m.translatedTitle == ""
		m.needSchedule = strings.TrimSpace(m.schedule) != "" && m.translatedSchedule == ""
		if m.needTitle || m.needSchedule {
			misses = append(misses, m)
		}
	}

	if len(misses) > opts.maxMisses {
		misses = misses[:opts.maxMisses]
	}
	if len(misses) > 0 {
		runTranslationBatches(tctx, opts.timeout, len(misses), notificationBatchSize, func(batchCtx context.Context, start, end int) {
			s.translateNotificationEventBatch(batchCtx, saveCtx, lang, misses[start:end], cacheReadOK)
		})
		var pending []event_model.Event
		for _, m := range misses {
			// Only an event without any cached row is enqueued: the background job saves a row with just these
			// fields, which must not replace a fuller one.
			if (m.needTitle || m.needSchedule) && !m.hasRow && timedOut(tctx) {
				pending = append(pending, event_model.Event{ID: m.eventID, Title: m.title, Schedule: m.schedule})
			}
		}
		// Timed out: fill the cache in the background so the next request is a hit.
		if opts.enqueueOnTimeout && saveCtx.Err() == nil {
			s.enqueueEvents(lang, pending, true)
		}
	}

	for i := range out {
		if !out[i].Event.Valid {
			continue
		}
		m, ok := seen[int(out[i].Event.Int32)]
		if !ok {
			continue
		}
		if strings.TrimSpace(out[i].EventTitle) != "" && m.translatedTitle != "" {
			out[i].EventTitle = m.translatedTitle
		}
		if strings.TrimSpace(out[i].EventSchedule) != "" && m.translatedSchedule != "" {
			out[i].EventSchedule = m.translatedSchedule
		}
	}
}

func (s *TranslationService) translateAdminNotificationTexts(tctx context.Context, lang string, out []notification_model.Notification, opts notificationOptions) {
	seen := make(map[string]struct{})
	var uniqueTexts []string
	for _, n := range out {
		if !isAdminNotification(n) {
			continue
		}
		trimmed := strings.TrimSpace(n.Text)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; !ok {
			seen[trimmed] = struct{}{}
			uniqueTexts = append(uniqueTexts, trimmed)
		}
	}
	if len(uniqueTexts) == 0 {
		return
	}

	resolved := make(map[string]string, len(uniqueTexts))
	var misses []notificationTextMiss
	for _, text := range uniqueTexts {
		hash := textSourceHash(text)
		if cached, ok := s.getCachedText(lang, hash); ok {
			resolved[text] = cached
			continue
		}
		misses = append(misses, notificationTextMiss{text: text, hash: hash})
	}

	if len(misses) > opts.maxMisses {
		misses = misses[:opts.maxMisses]
	}
	if len(misses) > 0 {
		runTranslationBatches(tctx, opts.timeout, len(misses), notificationBatchSize, func(batchCtx context.Context, start, end int) {
			s.translateNotificationTextBatch(batchCtx, lang, misses[start:end])
		})
		for _, m := range misses {
			if strings.TrimSpace(m.translated) != "" {
				resolved[m.text] = m.translated
			}
		}
	}

	for i := range out {
		if !isAdminNotification(out[i]) {
			continue
		}
		if translated, ok := resolved[strings.TrimSpace(out[i].Text)]; ok {
			out[i].Text = translated
		}
	}
}

func (s *TranslationService) translateNotificationTextBatch(tctx context.Context, lang string, batch []notificationTextMiss) {
	texts := newTextBatch()
	for _, m := range batch {
		texts.add(m.text)
	}
	lookup, _ := s.translateTexts(tctx, lang, texts, "moderation notification texts", "notifications", len(batch))
	if lookup == nil {
		return
	}

	for i := range batch {
		m := &batch[i]
		translated, ok := lookup(m.text)
		if !ok {
			slog.Warn("upstream translator returned blank text for moderation notification; skipping cache", "lang", lang)
			continue
		}
		m.translated = translated
		s.putCachedText(lang, m.hash, translated)
	}
}

func isAdminNotification(n notification_model.Notification) bool {
	return n.Action == notification_model.ActionModeration ||
		notification_model.DeriveAction(n) == notification_model.ActionModeration
}

func (s *TranslationService) getCachedText(lang, hash string) (string, bool) {
	s.textCacheMu.RLock()
	defer s.textCacheMu.RUnlock()
	if s.textCache == nil {
		return "", false
	}
	translated, ok := s.textCache[textCacheKey{lang: lang, hash: hash}]
	return translated, ok
}

func (s *TranslationService) putCachedText(lang, hash, translated string) {
	key := textCacheKey{lang: lang, hash: hash}
	s.textCacheMu.Lock()
	defer s.textCacheMu.Unlock()
	if s.textCache == nil {
		s.textCache = make(map[textCacheKey]string)
	}
	if _, exists := s.textCache[key]; !exists && len(s.textCache) >= maxTextCacheEntries {
		clear(s.textCache)
	}
	s.textCache[key] = translated
}

func (s *TranslationService) translateNotificationEventBatch(tctx, saveCtx context.Context, lang string, batch []*notificationEventMiss, cacheReadOK bool) {
	texts := newTextBatch()
	for _, m := range batch {
		if m.needTitle {
			texts.add(m.title)
		}
		if m.needSchedule {
			texts.add(m.schedule)
		}
	}
	lookup, _ := s.translateTexts(tctx, lang, texts, "notification event titles and schedules", "events", len(batch))
	if lookup == nil {
		return
	}

	for _, m := range batch {
		var title, schedule string
		okTitle, okSchedule := true, true
		if m.needTitle {
			title, okTitle = lookup(m.title)
		}
		if m.needSchedule {
			schedule, okSchedule = lookup(m.schedule)
		}
		if okTitle && m.needTitle {
			m.translatedTitle, m.needTitle = title, false
		}
		if okSchedule && m.needSchedule {
			m.translatedSchedule, m.needSchedule = schedule, false
		}
		if !okTitle || !okSchedule {
			slog.Warn("upstream translator returned blank text for a notification event; skipping cache", "event", m.eventID, "lang", lang)
			continue
		}
		// Without a reliable read of the cache, writing could replace a fuller translation.
		if !cacheReadOK {
			continue
		}
		if err := s.saveNotificationTranslation(saveCtx, lang, m); err != nil {
			slog.Warn("could not cache the translation of the notification event", "event", m.eventID, "lang", lang, "error", err)
		}
	}
}

// saveNotificationTranslation caches the translated title and schedule of a notification event. A new row has only
// these two fields (notificationSourceHash); an existing row only gets the fields it lacks, so a fuller translation is
// never replaced and its SourceHash keeps describing the fields it was translated from.
func (s *TranslationService) saveNotificationTranslation(ctx context.Context, lang string, m *notificationEventMiss) error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	fresh, err := s.repository.GetTranslations(ctx, lang, []int{m.eventID})
	if err != nil {
		return err
	}
	row, ok := fresh[m.eventID]
	if !ok {
		return s.repository.SaveTranslation(ctx, lang, m.eventID, translation_repository.Translation{
			Title:      m.translatedTitle,
			Schedule:   m.translatedSchedule,
			SourceHash: notificationSourceHash(m.title, m.schedule),
		})
	}
	changed := false
	if strings.TrimSpace(row.Title) == "" && strings.TrimSpace(m.translatedTitle) != "" {
		row.Title, changed = m.translatedTitle, true
	}
	if strings.TrimSpace(row.Schedule) == "" && strings.TrimSpace(m.translatedSchedule) != "" {
		row.Schedule, changed = m.translatedSchedule, true
	}
	if !changed {
		return nil
	}
	return s.repository.SaveTranslation(ctx, lang, m.eventID, row)
}

// timedOut reports whether ctx's deadline has passed; a child timer can fire before ctx.Err() flips on the parent.
func timedOut(ctx context.Context) bool {
	dl, ok := ctx.Deadline()
	return ctx.Err() != nil || (ok && !time.Now().Before(dl))
}

func needsTranslation(lang string) bool {
	return lang != language_model.Default && language_model.Valid(lang)
}

func (s *TranslationService) loadCachedTranslations(
	ctx context.Context,
	lang string,
	ids []int,
	warnMsg string,
) map[int]translation_repository.Translation {
	cached, err := s.repository.GetTranslations(ctx, lang, ids)
	if err != nil {
		slog.Warn(warnMsg, "lang", lang, "error", err)
		return nil
	}
	return cached
}

// runTranslationBatches splits total uncached items into bounded concurrent batches under a shared timeout.
func runTranslationBatches(ctx context.Context, timeout time.Duration, total, size int, fn func(tctx context.Context, start, end int)) {
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if total <= size {
		fn(tctx, 0, total)
		return
	}

	sem := make(chan struct{}, maxConcurrentBatches)
	var wg sync.WaitGroup
	for start := 0; start < total; start += size {
		end := min(start+size, total)
		wg.Add(1)
		sem <- struct{}{}
		go func(start, end int) {
			defer wg.Done()
			defer func() { <-sem }()
			fn(tctx, start, end)
		}(start, end)
	}
	wg.Wait()
}

type textBatch struct {
	texts []string
	index map[string]int
}

func newTextBatch() *textBatch {
	return &textBatch{index: make(map[string]int)}
}

func (b *textBatch) add(raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return
	}
	if _, ok := b.index[trimmed]; ok {
		return
	}
	b.index[trimmed] = len(b.texts)
	b.texts = append(b.texts, trimmed)
}

// translateTexts calls the upstream translator for the unique texts in b and returns a lookup
// function mapping each raw input to its translation (reporting ok=false if the upstream returned
// blank text for a non-empty input). Returns nil when nothing needs translation or the call fails.
func (s *TranslationService) translateTexts(
	tctx context.Context,
	lang string,
	b *textBatch,
	label string,
	countKey string,
	count int,
) (func(string) (string, bool), error) {
	if len(b.texts) == 0 {
		return nil, nil
	}
	if s.client == nil {
		return nil, translate_client.ErrDisabled
	}
	out, err := s.client.Translate(tctx, b.texts, language_model.Default, lang)
	if err == nil && len(out) != len(b.texts) {
		err = fmt.Errorf("expected %d translations, got %d", len(b.texts), len(out))
	}
	if err != nil {
		if !errors.Is(err, translate_client.ErrDisabled) {
			slog.Warn("could not translate "+label+"; using the original text", countKey, count, "lang", lang, "error", err)
		}
		return nil, err
	}
	return func(raw string) (string, bool) {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return raw, true
		}
		translated := out[b.index[trimmed]]
		if strings.TrimSpace(translated) == "" {
			return raw, false
		}
		return translated, true
	}, nil
}

// translateCachedAndEnqueue applies all full and partial cached translations immediately and enqueues
// misses for asynchronous background translation so list, search and map endpoints never block on the
// upstream translator.
// TODO(DP-049): preserves valid 2-field/title-only cached translations as fallback while the full
// 6-field translation is queued in the background, and rejects blank upstream translations so cache
// rows are never poisoned.
func (s *TranslationService) translateCachedAndEnqueue(ctx context.Context, lang string, events []*event_model.Event) {
	if !needsTranslation(lang) || len(events) == 0 {
		return
	}

	ids := make([]int, len(events))
	for i, e := range events {
		ids[i] = e.ID
	}
	cached := s.loadCachedTranslations(ctx, lang, ids, "could not read the cached translations")

	var misses []event_model.Event
	for _, e := range events {
		hash := sourceHash(e)
		if t, ok := cached[e.ID]; ok {
			if t.SourceHash == hash {
				applyFullTranslation(e, t)
				continue
			}
			// Snapshot original Catalan fields before applying partial fallback so background upgrade hashes/translates Catalan texts.
			if len(misses) < maxEnqueuePerRequest && hasTranslatableEventText(e) {
				misses = append(misses, copyTranslatableEvent(e))
			}
			if p, ok := cachedPartial(e, t); ok {
				applyPartialTranslation(e, p)
			}
			continue
		}
		if len(misses) < maxEnqueuePerRequest && hasTranslatableEventText(e) {
			misses = append(misses, copyTranslatableEvent(e))
		}
	}

	if len(misses) > 0 {
		s.enqueueEvents(lang, misses, true)
	}
}

func applyFullTranslation(e *event_model.Event, t translation_repository.Translation) {
	e.Title = t.Title
	e.Subtitle = t.Subtitle
	e.Description = t.Description
	e.Schedule = t.Schedule
	e.Tickets = t.Tickets
	e.URLnames = t.URLNames
}

func applyPartialTranslation(e *event_model.Event, t translation_repository.Translation) {
	if strings.TrimSpace(e.Title) != "" && strings.TrimSpace(t.Title) != "" {
		e.Title = t.Title
	}
	if strings.TrimSpace(e.Description) != "" && strings.TrimSpace(t.Description) != "" {
		e.Description = t.Description
	}
	if strings.TrimSpace(e.Schedule) != "" && strings.TrimSpace(t.Schedule) != "" {
		e.Schedule = t.Schedule
	}
}

// cachedPartial returns the fields of a partial cached row (written by the interest test or by a notification) that
// were translated from the current texts of e. Fields merged later into the row are left out: its SourceHash does not
// cover them.
func cachedPartial(e *event_model.Event, t translation_repository.Translation) (translation_repository.Translation, bool) {
	switch t.SourceHash {
	case questionSourceHash(e.Title, e.Description), titleSourceHash(e.Title):
		return translation_repository.Translation{Title: t.Title, Description: t.Description, SourceHash: t.SourceHash}, true
	case notificationSourceHash(e.Title, e.Schedule):
		return translation_repository.Translation{Title: t.Title, Schedule: t.Schedule, SourceHash: t.SourceHash}, true
	}
	return translation_repository.Translation{}, false
}

func copyTranslatableEvent(e *event_model.Event) event_model.Event {
	return event_model.Event{
		ID:          e.ID,
		Title:       e.Title,
		Subtitle:    e.Subtitle,
		Description: e.Description,
		Schedule:    e.Schedule,
		Tickets:     e.Tickets,
		URLnames:    e.URLnames,
	}
}

func hasTranslatableEventText(e *event_model.Event) bool {
	return strings.TrimSpace(e.Title) != "" ||
		strings.TrimSpace(e.Subtitle) != "" ||
		strings.TrimSpace(e.Description) != "" ||
		strings.TrimSpace(e.Schedule) != "" ||
		strings.TrimSpace(e.Tickets) != "" ||
		strings.TrimSpace(e.URLnames) != ""
}

func (s *TranslationService) enqueueEvents(lang string, events []event_model.Event, high bool) {
	if s.client == nil || !needsTranslation(lang) || len(events) == 0 {
		return
	}
	s.bgMu.Lock()
	defer s.bgMu.Unlock()
	if s.bgInFlight == nil {
		s.bgInFlight = make(map[bgKey]bgEntry)
	}
	added := false
	for _, e := range events {
		if e.ID <= 0 || !hasTranslatableEventText(&e) {
			continue
		}
		if s.enqueueJobLocked(bgJob{
			key:   bgKey{lang: lang, eventID: e.ID, kind: bgKindEvent},
			event: copyTranslatableEvent(&e),
		}, high) {
			added = true
		}
	}
	if added {
		s.ensureWorkersLocked()
	}
}

func (s *TranslationService) enqueueQuestions(lang string, questions []preference_model.TestQuestion, high bool) {
	if s.client == nil || !needsTranslation(lang) || len(questions) == 0 {
		return
	}
	s.bgMu.Lock()
	defer s.bgMu.Unlock()
	if s.bgInFlight == nil {
		s.bgInFlight = make(map[bgKey]bgEntry)
	}
	added := false
	for _, q := range questions {
		if q.EventID <= 0 || (strings.TrimSpace(q.Title) == "" && strings.TrimSpace(q.Description) == "") {
			continue
		}
		if s.enqueueJobLocked(bgJob{
			key:      bgKey{lang: lang, eventID: q.EventID, kind: bgKindQuestion},
			question: q,
		}, high) {
			added = true
		}
	}
	if added {
		s.ensureWorkersLocked()
	}
}

func (s *TranslationService) enqueueJobLocked(job bgJob, high bool) bool {
	if high {
		if entry, exists := s.bgInFlight[job.key]; exists {
			if entry.state == bgStateHigh || entry.state == bgStateRunning {
				return false
			}
			// Promote a pending low-priority warming job to high priority when space allows.
		}
		if job.key.kind == bgKindQuestion {
			fullKey := bgKey{lang: job.key.lang, eventID: job.key.eventID, kind: bgKindEvent}
			if entry, exists := s.bgInFlight[fullKey]; exists && (entry.state == bgStateHigh || entry.state == bgStateRunning) {
				return false
			}
		}
		if len(s.bgHighQueue) >= maxHighQueueSize {
			return false
		}
		s.bgGen++
		job.gen = s.bgGen
		s.bgInFlight[job.key] = bgEntry{state: bgStateHigh, gen: job.gen}
		s.bgHighQueue = append(s.bgHighQueue, job)
		return true
	}

	if _, exists := s.bgInFlight[job.key]; exists {
		return false
	}
	if job.key.kind == bgKindQuestion {
		fullKey := bgKey{lang: job.key.lang, eventID: job.key.eventID, kind: bgKindEvent}
		if _, exists := s.bgInFlight[fullKey]; exists {
			return false
		}
	}
	if len(s.bgLowQueue) >= maxLowQueueSize {
		return false
	}
	s.bgGen++
	job.gen = s.bgGen
	s.bgInFlight[job.key] = bgEntry{state: bgStateLow, gen: job.gen}
	s.bgLowQueue = append(s.bgLowQueue, job)
	return true
}

func (s *TranslationService) ensureWorkersLocked() {
	pending := len(s.bgHighQueue) + len(s.bgLowQueue)
	if pending == 0 {
		return
	}
	wantWorkers := min(maxBGWorkers, (pending+batchSize-1)/batchSize)
	if wantWorkers < 1 {
		wantWorkers = 1
	}
	for s.bgWorkers < wantWorkers {
		s.bgWorkers++
		s.bgWG.Add(1)
		go s.runBGWorker()
	}
}

func (s *TranslationService) runBGWorker() {
	defer s.bgWG.Done()
	var fails int
	backoff := bgBackoffBase
	for {
		batch := s.popBGBatch()
		if len(batch) == 0 {
			return
		}
		err := s.processBGBatch(batch)
		disabled := errors.Is(err, translate_client.ErrDisabled)
		failed := err != nil && !disabled
		if failed {
			fails++
		} else {
			fails, backoff = 0, bgBackoffBase
		}
		s.finishBGBatch(batch, disabled, fails >= maxBGFailuresBeforeDrop)
		if failed {
			bgSleep(backoff)
			backoff = min(backoff*2, bgBackoffMax)
		}
	}
}

func (s *TranslationService) popBGBatch() []bgJob {
	s.bgMu.Lock()
	defer s.bgMu.Unlock()

	if batch := s.popBatchLocked(&s.bgHighQueue, bgStateHigh); len(batch) > 0 {
		return batch
	}
	if batch := s.popBatchLocked(&s.bgLowQueue, bgStateLow); len(batch) > 0 {
		return batch
	}
	s.bgWorkers--
	return nil
}

func (s *TranslationService) popBatchLocked(queue *[]bgJob, wantState bgState) []bgJob {
	q := *queue
	if len(q) == 0 {
		return nil
	}

	var (
		batch      []bgJob
		targetKind bgJobKind
		targetLang string
		limit      int
	)

	kept := q[:0]
	for _, job := range q {
		entry, ok := s.bgInFlight[job.key]
		if !ok || entry.gen != job.gen || entry.state != wantState {
			continue
		}
		if len(batch) == 0 {
			targetKind = job.key.kind
			targetLang = job.key.lang
			limit = batchSize
			if targetKind == bgKindQuestion {
				limit = questionBatchSize
			}
		}
		if len(batch) < limit && job.key.kind == targetKind && job.key.lang == targetLang {
			s.bgInFlight[job.key] = bgEntry{state: bgStateRunning, gen: job.gen}
			batch = append(batch, job)
			continue
		}
		kept = append(kept, job)
	}
	if len(kept) == 0 {
		*queue = nil
	} else {
		clear(kept[len(kept):len(q)])
		*queue = kept
	}
	return batch
}

func (s *TranslationService) processBGBatch(batch []bgJob) error {
	bgCtx, cancel := context.WithTimeout(context.Background(), bgTranslateTimeout)
	defer cancel()

	lang := batch[0].key.lang
	switch batch[0].key.kind {
	case bgKindEvent:
		return s.processBGEventBatch(bgCtx, lang, batch)
	case bgKindQuestion:
		return s.processBGQuestionBatch(bgCtx, lang, batch)
	default:
		return nil
	}
}

func (s *TranslationService) processBGEventBatch(bgCtx context.Context, lang string, jobs []bgJob) error {
	ids := make([]int, len(jobs))
	for i := range jobs {
		ids[i] = jobs[i].event.ID
	}
	cached := s.loadCachedTranslations(bgCtx, lang, ids, "could not read cached translations in background worker")

	events := make([]event_model.Event, len(jobs))
	batch := make([]*event_model.Event, 0, len(jobs))
	for i := range jobs {
		events[i] = jobs[i].event
		if t, ok := cached[events[i].ID]; ok && t.SourceHash == sourceHash(&events[i]) {
			continue
		}
		batch = append(batch, &events[i])
	}
	if len(batch) == 0 {
		return nil
	}

	upgraded := make([]bool, len(batch))
	return s.translateBatch(bgCtx, bgCtx, lang, batch, upgraded)
}

func (s *TranslationService) processBGQuestionBatch(bgCtx context.Context, lang string, jobs []bgJob) error {
	ids := make([]int, len(jobs))
	for i := range jobs {
		ids[i] = jobs[i].question.EventID
	}
	cached, err := s.repository.GetTranslations(bgCtx, lang, ids)
	if err != nil {
		slog.Warn("could not read cached translations for background test questions", "lang", lang, "error", err)
		return nil
	}

	questions := make([]preference_model.TestQuestion, len(jobs))
	batch := make([]*preference_model.TestQuestion, 0, len(jobs))
	for i := range jobs {
		questions[i] = jobs[i].question
		if t, ok := cached[questions[i].EventID]; ok && hasQuestionTranslation(&questions[i], t) {
			continue
		}
		batch = append(batch, &questions[i])
	}
	if len(batch) == 0 {
		return nil
	}

	return s.translateQuestionBatch(bgCtx, bgCtx, lang, batch)
}

func (s *TranslationService) finishBGBatch(batch []bgJob, disabled, dropLow bool) {
	s.bgMu.Lock()
	defer s.bgMu.Unlock()
	for _, job := range batch {
		if entry, ok := s.bgInFlight[job.key]; ok && entry.gen == job.gen {
			delete(s.bgInFlight, job.key)
		}
	}
	if disabled {
		s.bgHighQueue = nil
	}
	if disabled || dropLow {
		s.bgLowQueue = nil
		for k, entry := range s.bgInFlight {
			if entry.state == bgStateLow || (disabled && entry.state == bgStateHigh) {
				delete(s.bgInFlight, k)
			}
		}
	}
}

func (s *TranslationService) translateBatch(tctx, saveCtx context.Context, lang string, batch []*event_model.Event, upgraded []bool) error {
	lookup, err := s.translateTexts(tctx, lang, collectTexts(batch), "the events", "events", len(batch))
	if lookup == nil {
		return err
	}
	for i, e := range batch {
		hash := sourceHash(e)
		complete := true
		var ok bool
		for _, field := range []*string{&e.Title, &e.Subtitle, &e.Description, &e.Schedule, &e.Tickets} {
			if *field, ok = lookup(*field); !ok {
				complete = false
			}
		}
		if strings.TrimSpace(e.URLnames) != "" {
			parts := strings.Split(e.URLnames, ",")
			for j, part := range parts {
				if parts[j], ok = lookup(part); !ok {
					complete = false
				}
			}
			e.URLnames = strings.Join(parts, ",")
		}
		if !complete {
			slog.Warn("upstream translator returned blank text for event; skipping cache", "event", e.ID, "lang", lang)
			continue
		}
		upgraded[i] = true
		if err := s.saveTranslation(saveCtx, lang, e.ID, translation_repository.Translation{
			Title:       e.Title,
			Subtitle:    e.Subtitle,
			Description: e.Description,
			Schedule:    e.Schedule,
			Tickets:     e.Tickets,
			URLNames:    e.URLnames,
			SourceHash:  hash,
		}, false); err != nil {
			slog.Warn("could not cache the translation of the event", "event", e.ID, "lang", lang, "error", err)
		}
	}
	return nil
}

// saveTranslation upserts a cached translation. When preserveFuller is set, a partial writer
// (interest-test question or notification title) leaves an existing row untouched if that row
// already has text in a field this write would blank out.
func (s *TranslationService) saveTranslation(ctx context.Context, lang string, eventID int, t translation_repository.Translation, preserveFuller bool) error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	if preserveFuller {
		fresh, err := s.repository.GetTranslations(ctx, lang, []int{eventID})
		if err != nil {
			return err
		}
		if existing, ok := fresh[eventID]; ok && rowIsFuller(existing, t) {
			return nil
		}
	}
	return s.repository.SaveTranslation(ctx, lang, eventID, t)
}

// rowIsFuller reports whether existing contains text in a field that incoming would store blank.
func rowIsFuller(existing, incoming translation_repository.Translation) bool {
	pairs := [][2]string{
		{incoming.Title, existing.Title},
		{incoming.Subtitle, existing.Subtitle},
		{incoming.Description, existing.Description},
		{incoming.Schedule, existing.Schedule},
		{incoming.Tickets, existing.Tickets},
		{incoming.URLNames, existing.URLNames},
	}
	for _, pair := range pairs {
		if strings.TrimSpace(pair[0]) == "" && strings.TrimSpace(pair[1]) != "" {
			return true
		}
	}
	return false
}

// collectTexts gathers the unique non-empty trimmed texts to translate in a batch.
// URLnames is split by commas so each link label is translated independently without losing the comma alignment
// with related-urls.
func collectTexts(batch []*event_model.Event) *textBatch {
	b := newTextBatch()
	for _, e := range batch {
		for _, field := range []string{e.Title, e.Subtitle, e.Description, e.Schedule, e.Tickets} {
			b.add(field)
		}
		if strings.TrimSpace(e.URLnames) != "" {
			for _, part := range strings.Split(e.URLnames, ",") {
				b.add(part)
			}
		}
	}
	return b
}

// textSourceHash identifies a free-text notification body cached in memory by TranslateNotifications.
func textSourceHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// titleSourceHash identifies the single title field translated by TranslateNotifications.
func titleSourceHash(title string) string {
	return sourceHash(&event_model.Event{Title: title})
}

// questionSourceHash identifies the 2 fields translated by TranslateTestQuestions.
// notificationSourceHash identifies a row cached by a notification, with the title and the schedule of the event.
func notificationSourceHash(title, schedule string) string {
	return sourceHash(&event_model.Event{Title: title, Schedule: schedule})
}

func questionSourceHash(title, description string) string {
	return sourceHash(&event_model.Event{Title: title, Description: description})
}

// sourceHash identifies the original translatable texts of an event; NUL separators avoid collisions across fields.
func sourceHash(e *event_model.Event) string {
	h := sha256.New()
	fields := []string{e.Title, e.Subtitle, e.Description, e.Schedule, e.Tickets, e.URLnames}
	for i, f := range fields {
		if i > 0 {
			h.Write([]byte{0})
		}
		h.Write([]byte(f))
	}
	return hex.EncodeToString(h.Sum(nil))
}
