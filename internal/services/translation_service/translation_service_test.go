package translation_service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"api-aprop/internal/clients/translate_client"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/preference_model"
	"api-aprop/internal/repositories/translation_repository"
	"github.com/jackc/pgx/v5/pgtype"
)

type fakeRepo struct {
	mu       sync.Mutex
	data     map[int]translation_repository.Translation
	getErr   error
	saveErr  error
	saved    int
	language string
}

func (f *fakeRepo) GetTranslations(_ context.Context, _ string, ids []int) (map[int]translation_repository.Translation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return nil, f.getErr
	}
	out := map[int]translation_repository.Translation{}
	for _, id := range ids {
		if t, ok := f.data[id]; ok {
			out[id] = t
		}
	}
	return out, nil
}

func (f *fakeRepo) SaveTranslation(_ context.Context, _ string, id int, t translation_repository.Translation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveErr != nil {
		return f.saveErr
	}
	if f.data == nil {
		f.data = map[int]translation_repository.Translation{}
	}
	f.data[id] = t
	f.saved++
	return nil
}

func (f *fakeRepo) Saved() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.saved
}

func (f *fakeRepo) GetUserLanguage(context.Context, string) (string, error) { return f.language, nil }

type multiLangRepo struct {
	mu    sync.Mutex
	data  map[string]map[int]translation_repository.Translation
	saved int
}

func (m *multiLangRepo) GetTranslations(_ context.Context, lang string, ids []int) (map[int]translation_repository.Translation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int]translation_repository.Translation{}
	langMap := m.data[lang]
	for _, id := range ids {
		if t, ok := langMap[id]; ok {
			out[id] = t
		}
	}
	return out, nil
}

func (m *multiLangRepo) SaveTranslation(_ context.Context, lang string, id int, t translation_repository.Translation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data == nil {
		m.data = map[string]map[int]translation_repository.Translation{}
	}
	if m.data[lang] == nil {
		m.data[lang] = map[int]translation_repository.Translation{}
	}
	m.data[lang][id] = t
	m.saved++
	return nil
}

func (m *multiLangRepo) GetUserLanguage(context.Context, string) (string, error) { return "", nil }

func event(id int, title, description string) event_model.Event {
	return event_model.Event{ID: id, Title: title, Description: description}
}

func fullEvent(id int) event_model.Event {
	return event_model.Event{
		ID:          id,
		Title:       "Títol",
		Subtitle:    "Subtítol",
		Description: "Descripció",
		Schedule:    "De dimarts a diumenge, de 10 a 19 h",
		Tickets:     "Entrada gratuïta amb reserva prèvia",
		URLnames:    "Web oficial,Compra d'entrades",
	}
}

func TestCatalanDoesNotTranslate(t *testing.T) {
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(&fakeRepo{}, client)
	in := fullEvent(1)
	got := svc.TranslateEvent(context.Background(), "ca", in)
	if got.Title != in.Title || got.Subtitle != in.Subtitle || got.Schedule != in.Schedule || got.Tickets != in.Tickets || got.URLnames != in.URLnames || client.Calls() != 0 {
		t.Errorf("got = %+v, calls = %d", got, client.Calls())
	}
}

func TestCacheMissTranslatesAndStoresAllFields(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := fullEvent(1)
	got := svc.TranslateEvent(context.Background(), "es", in)
	if got.Title != "[es] Títol" ||
		got.Subtitle != "[es] Subtítol" ||
		got.Description != "[es] Descripció" ||
		got.Schedule != "[es] De dimarts a diumenge, de 10 a 19 h" ||
		got.Tickets != "[es] Entrada gratuïta amb reserva prèvia" ||
		got.URLnames != "[es] Web oficial,[es] Compra d'entrades" {
		t.Errorf("unexpected translated event: %+v", got)
	}
	if client.Calls() != 1 || client.LastBatch() != 7 || repo.saved != 1 {
		t.Errorf("calls = %d, lastBatch = %d, saved = %d", client.Calls(), client.LastBatch(), repo.saved)
	}

	// The second request is served from the cache with every field intact
	got = svc.TranslateEvent(context.Background(), "es", in)
	if got.Title != "[es] Títol" ||
		got.Subtitle != "[es] Subtítol" ||
		got.Description != "[es] Descripció" ||
		got.Schedule != "[es] De dimarts a diumenge, de 10 a 19 h" ||
		got.Tickets != "[es] Entrada gratuïta amb reserva prèvia" ||
		got.URLnames != "[es] Web oficial,[es] Compra d'entrades" ||
		client.Calls() != 1 {
		t.Errorf("cache hit: got = %+v, calls = %d", got, client.Calls())
	}
}

func TestChangedEventFieldInvalidatesCache(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*event_model.Event)
		check  func(event_model.Event) bool
	}{
		{"title", func(e *event_model.Event) { e.Title = "Títol nou" }, func(e event_model.Event) bool { return e.Title == "[en] Títol nou" }},
		{"subtitle", func(e *event_model.Event) { e.Subtitle = "Subtítol nou" }, func(e event_model.Event) bool { return e.Subtitle == "[en] Subtítol nou" }},
		{"description", func(e *event_model.Event) { e.Description = "Descripció nova" }, func(e event_model.Event) bool { return e.Description == "[en] Descripció nova" }},
		{"schedule", func(e *event_model.Event) { e.Schedule = "Dissabtes a les 18 h" }, func(e event_model.Event) bool { return e.Schedule == "[en] Dissabtes a les 18 h" }},
		{"tickets", func(e *event_model.Event) { e.Tickets = "10 euros" }, func(e event_model.Event) bool { return e.Tickets == "[en] 10 euros" }},
		{"url-names", func(e *event_model.Event) { e.URLnames = "Més informació" }, func(e event_model.Event) bool { return e.URLnames == "[en] Més informació" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, client := &fakeRepo{}, &translate_client.FakeClient{}
			svc := NewTranslationService(repo, client)
			base := fullEvent(1)
			svc.TranslateEvent(context.Background(), "en", base)

			updated := base
			tt.mutate(&updated)
			got := svc.TranslateEvent(context.Background(), "en", updated)
			if !tt.check(got) || client.Calls() != 2 {
				t.Errorf("got = %+v, calls = %d, want 2", got, client.Calls())
			}
		})
	}
}

func TestURLNamesPreservesEmptySlotsAndTrimsParts(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := event_model.Event{
		ID:       1,
		Title:    "Festa",
		URLnames: ", Web oficial , Més informació",
	}
	got := svc.TranslateEvent(context.Background(), "es", in)
	if got.URLnames != ",[es] Web oficial,[es] Més informació" {
		t.Errorf("url-names = %q, want %q", got.URLnames, ",[es] Web oficial,[es] Més informació")
	}
	if client.LastBatch() != 3 {
		t.Errorf("lastBatch = %d, want 3", client.LastBatch())
	}
}

func TestDeduplicatesIdenticalTextsInBatch(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := []event_model.Event{
		{ID: 1, Title: "Concert", Tickets: "Entrada gratuïta", URLnames: "Més informació"},
		{ID: 2, Title: "Exposició", Tickets: "Entrada gratuïta", URLnames: "Més informació,Web"},
	}
	// First call returns immediately and fills the cache asynchronously.
	first := svc.TranslateEvents(context.Background(), "es", in)
	if first[0].Title != "Concert" || first[1].Title != "Exposició" {
		t.Errorf("cold call should return original immediately, got %+v", first)
	}
	svc.waitBackground()

	// Unique texts: Concert, Entrada gratuïta, Més informació, Exposició, Web = 5 (not 7)
	if client.Calls() != 1 || client.LastBatch() != 5 {
		t.Errorf("calls = %d, lastBatch = %d, want 1 and 5", client.Calls(), client.LastBatch())
	}
	got := svc.TranslateEvents(context.Background(), "es", in)
	if got[0].Tickets != "[es] Entrada gratuïta" || got[1].Tickets != "[es] Entrada gratuïta" {
		t.Errorf("tickets = %q / %q", got[0].Tickets, got[1].Tickets)
	}
	if got[0].URLnames != "[es] Més informació" || got[1].URLnames != "[es] Més informació,[es] Web" {
		t.Errorf("url-names = %q / %q", got[0].URLnames, got[1].URLnames)
	}
	if client.Calls() != 1 {
		t.Errorf("second call should hit cache, got calls = %d", client.Calls())
	}
}

func TestTranslateEventsMixesHitsAndMisses(t *testing.T) {
	cachedEv := event(1, "A", "B")
	repo := &fakeRepo{data: map[int]translation_repository.Translation{
		1: {Title: "cached", Description: "cached d", SourceHash: sourceHash(&cachedEv)},
	}}
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := []event_model.Event{cachedEv, event(2, "C", "")}

	// First call returns cached hit immediately and original text for miss while warming in background.
	got := svc.TranslateEvents(context.Background(), "en", in)
	if got[0].Title != "cached" || got[1].Title != "C" || got[1].Description != "" {
		t.Errorf("first call got %+v", got)
	}
	if in[1].Title != "C" {
		t.Error("the input slice must not be modified")
	}

	svc.waitBackground()
	if client.Calls() != 1 || repo.Saved() != 1 {
		t.Errorf("calls = %d, saved = %d, want 1 and 1", client.Calls(), repo.Saved())
	}

	// Subsequent call serves both from cache with zero upstream calls.
	got2 := svc.TranslateEvents(context.Background(), "en", in)
	if got2[0].Title != "cached" || got2[1].Title != "[en] C" || got2[1].Description != "" || client.Calls() != 1 {
		t.Errorf("second call got %+v, calls = %d", got2, client.Calls())
	}
}

func TestTranslateMapEvents(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := []event_model.MapEvent{{Event: fullEvent(1), HasFriends: true}}

	first := svc.TranslateMapEvents(context.Background(), "es", in)
	if first[0].Title != "Títol" || !first[0].HasFriends {
		t.Errorf("first call got %+v", first[0])
	}
	svc.waitBackground()

	got := svc.TranslateMapEvents(context.Background(), "es", in)
	if got[0].Title != "[es] Títol" || got[0].Subtitle != "[es] Subtítol" || got[0].Schedule != "[es] De dimarts a diumenge, de 10 a 19 h" || !got[0].HasFriends {
		t.Errorf("got %+v", got[0])
	}
	if client.Calls() != 1 {
		t.Errorf("calls = %d, want 1", client.Calls())
	}
}

func TestFallbackToOriginal(t *testing.T) {
	tests := []struct {
		name   string
		repo   *fakeRepo
		client *translate_client.FakeClient
	}{
		{"client error", &fakeRepo{}, &translate_client.FakeClient{Err: errors.New("down")}},
		{"client disabled", &fakeRepo{}, &translate_client.FakeClient{Err: translate_client.ErrDisabled}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := fullEvent(1)
			got := NewTranslationService(tt.repo, tt.client).TranslateEvent(context.Background(), "es", in)
			if got.Title != in.Title || got.Subtitle != in.Subtitle || got.Description != in.Description || got.Schedule != in.Schedule || got.Tickets != in.Tickets || got.URLnames != in.URLnames || tt.repo.saved != 0 {
				t.Errorf("got %+v, saved = %d", got, tt.repo.saved)
			}
		})
	}
}

func TestRepositoryErrorsDoNotFail(t *testing.T) {
	repo := &fakeRepo{getErr: errors.New("db"), saveErr: errors.New("db")}
	got := NewTranslationService(repo, &translate_client.FakeClient{}).TranslateEvent(context.Background(), "es", event(1, "A", "B"))
	if got.Title != "[es] A" {
		t.Errorf("title = %q", got.Title)
	}
}

func TestUserLanguage(t *testing.T) {
	lang, err := NewTranslationService(&fakeRepo{language: "en"}, &translate_client.FakeClient{}).UserLanguage(context.Background(), "u")
	if err != nil || lang != "en" {
		t.Errorf("lang = %q, err = %v", lang, err)
	}
}

func TestMissesAreBatchedInOneRequest(t *testing.T) {
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(&fakeRepo{}, client)
	in := []event_model.Event{event(1, "A", "B"), event(2, "C", ""), event(3, "D", "E")}
	svc.TranslateEvents(context.Background(), "es", in)
	svc.waitBackground()

	if client.Calls() != 1 || client.LastBatch() != 5 {
		t.Errorf("calls = %d, batch = %d, want 1 and 5", client.Calls(), client.LastBatch())
	}
	got := svc.TranslateEvents(context.Background(), "es", in)
	if got[0].Title != "[es] A" || got[1].Description != "" || got[2].Description != "[es] E" {
		t.Errorf("got %+v", got)
	}
}

func TestTimeoutFallsBackToOriginalAndEnqueuesBackgroundFill(t *testing.T) {
	old := translateTimeout
	translateTimeout = 20 * time.Millisecond
	defer func() { translateTimeout = old }()
	repo := &fakeRepo{}
	svc := NewTranslationService(repo, &translate_client.FakeClient{Delay: 80 * time.Millisecond})
	got := svc.TranslateEvent(context.Background(), "es", event(1, "Títol", "Descripció"))
	if got.Title != "Títol" || repo.Saved() != 0 {
		t.Errorf("got %+v, saved = %d", got, repo.Saved())
	}
	// Background worker finishes populating the cache even after the short sync timeout fired.
	svc.waitBackground()
	if repo.Saved() != 1 {
		t.Errorf("after background fill: saved = %d, want 1", repo.Saved())
	}
	got2 := svc.TranslateEvent(context.Background(), "es", event(1, "Títol", "Descripció"))
	if got2.Title != "[es] Títol" || got2.Description != "[es] Descripció" {
		t.Errorf("second call should hit cache: got %+v", got2)
	}
}

func TestMissesAreCapped(t *testing.T) {
	client, repo := &translate_client.FakeClient{}, &fakeRepo{}
	svc := NewTranslationService(repo, client)
	in := make([]event_model.Event, maxEnqueuePerRequest+10)
	for i := range in {
		in[i] = event(i+1, "T", "")
	}
	svc.TranslateEvents(context.Background(), "en", in)
	svc.waitBackground()

	wantCalls := (maxEnqueuePerRequest + batchSize - 1) / batchSize
	if client.Calls() != wantCalls || repo.Saved() != maxEnqueuePerRequest {
		t.Errorf("calls = %d (want %d), saved = %d (want %d)", client.Calls(), wantCalls, repo.Saved(), maxEnqueuePerRequest)
	}
	got := svc.TranslateEvents(context.Background(), "en", in)
	if got[maxEnqueuePerRequest-1].Title != "[en] T" || got[maxEnqueuePerRequest].Title != "T" {
		t.Errorf("titles = %q / %q", got[maxEnqueuePerRequest-1].Title, got[maxEnqueuePerRequest].Title)
	}
	// Wait for the remaining 10 enqueued by the second call to finish cleanly before the test exits.
	svc.waitBackground()
}

type failingFirstBatchClient struct {
	failPrefix string
}

func (c *failingFirstBatchClient) Translate(_ context.Context, texts []string, _, target string) ([]string, error) {
	if len(texts) > 0 && texts[0] == c.failPrefix {
		return nil, errors.New("upstream timeout")
	}
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = "[" + target + "] " + text
	}
	return out, nil
}

func TestPartialBatchFailureStillCachesOtherBatches(t *testing.T) {
	repo := &fakeRepo{}
	in := make([]event_model.Event, batchSize*2)
	for i := range in {
		title := "ok"
		if i == 0 {
			title = "fail-batch"
		}
		in[i] = event(i+1, title, "")
	}
	svc := NewTranslationService(repo, &failingFirstBatchClient{failPrefix: "fail-batch"})
	svc.TranslateEvents(context.Background(), "es", in)
	svc.waitBackground()

	if repo.Saved() != batchSize {
		t.Errorf("saved = %d, want %d", repo.Saved(), batchSize)
	}
	got := svc.TranslateEvents(context.Background(), "es", in)
	svc.waitBackground()
	if got[0].Title != "fail-batch" {
		t.Errorf("failed batch event[0] = %q, want original", got[0].Title)
	}
	if got[batchSize].Title != "[es] ok" {
		t.Errorf("succeeded batch event[%d] = %q, want translated", batchSize, got[batchSize].Title)
	}
}

func TestTranslateTestQuestions_CatalanDoesNotTranslate(t *testing.T) {
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(&fakeRepo{}, client)
	in := []preference_model.TestQuestion{{EventID: 1, Title: "Concert", Description: "Música"}}
	got := svc.TranslateTestQuestions(context.Background(), "ca", in)
	if got[0].Title != "Concert" || got[0].Description != "Música" || client.Calls() != 0 {
		t.Errorf("got = %+v, calls = %d", got, client.Calls())
	}
}

func TestTranslateTestQuestions_CacheMissTranslatesAndCaches(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := []preference_model.TestQuestion{
		{EventID: 1, Title: "Concert", Description: "Música en directe", Categories: []string{"musica"}},
		{EventID: 2, Title: "Exposició", Description: "", Categories: []string{"art"}},
	}

	// First call returns immediately and triggers async cache population.
	got := svc.TranslateTestQuestions(context.Background(), "en", in)
	if got[0].Title != "Concert" || got[0].Description != "Música en directe" {
		t.Errorf("cold call got[0] = %+v", got[0])
	}
	if in[0].Title != "Concert" {
		t.Error("input slice must not be modified")
	}

	svc.waitBackground()
	if client.Calls() != 1 || repo.Saved() != 2 {
		t.Errorf("calls = %d, saved = %d, want 1 and 2", client.Calls(), repo.Saved())
	}

	// Second call hits the cache without calling the translator again.
	got2 := svc.TranslateTestQuestions(context.Background(), "en", in)
	if got2[0].Title != "[en] Concert" || got2[0].Description != "[en] Música en directe" || got2[1].Title != "[en] Exposició" || got2[1].Description != "" || client.Calls() != 1 {
		t.Errorf("cache hit: got = %+v, calls = %d", got2, client.Calls())
	}
}

func TestTranslateTestQuestions_ReusesFullEventCacheWithoutOverwriting(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	full := fullEvent(42)
	svc.TranslateEvent(context.Background(), "es", full)
	callsBefore := client.Calls()
	savedBefore := repo.Saved()

	got := svc.TranslateTestQuestions(context.Background(), "es", []preference_model.TestQuestion{
		{EventID: 42, Title: full.Title, Description: full.Description},
	})
	svc.waitBackground()
	if got[0].Title != "[es] Títol" || got[0].Description != "[es] Descripció" {
		t.Errorf("got = %+v", got[0])
	}
	if client.Calls() != callsBefore || repo.Saved() != savedBefore {
		t.Errorf("expected full cache reuse without overwrite: calls %d->%d, saved %d->%d", callsBefore, client.Calls(), savedBefore, repo.Saved())
	}
	if repo.data[42].Schedule != "[es] De dimarts a diumenge, de 10 a 19 h" {
		t.Errorf("full event cached fields must remain intact, got %+v", repo.data[42])
	}
}

func TestTranslateTestQuestions_TranslatesAll25Questions(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := make([]preference_model.TestQuestion, 25)
	for i := range in {
		in[i] = preference_model.TestQuestion{EventID: i + 1, Title: "Títol", Description: "Descripció"}
	}
	svc.TranslateTestQuestions(context.Background(), "es", in)
	svc.waitBackground()
	if repo.Saved() != 25 {
		t.Errorf("saved = %d, want 25", repo.Saved())
	}
	callsAfterWarm := client.Calls()

	got := svc.TranslateTestQuestions(context.Background(), "es", in)
	for i, q := range got {
		if q.Title != "[es] Títol" || q.Description != "[es] Descripció" {
			t.Fatalf("question[%d] = %+v, want translated", i, q)
		}
	}
	if client.Calls() != callsAfterWarm {
		t.Errorf("second call should hit cache: calls %d -> %d", callsAfterWarm, client.Calls())
	}
}

func TestTranslateTestQuestions_FallbackToOriginalOnError(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewTranslationService(repo, &translate_client.FakeClient{Err: errors.New("translator down")})
	in := []preference_model.TestQuestion{{EventID: 1, Title: "Festa", Description: "Desc"}}
	got := svc.TranslateTestQuestions(context.Background(), "en", in)
	svc.waitBackground()
	if got[0].Title != "Festa" || got[0].Description != "Desc" || repo.Saved() != 0 {
		t.Errorf("got = %+v, saved = %d", got[0], repo.Saved())
	}
}

type blankAtIndexClient struct {
	blankIdx int
}

func (c blankAtIndexClient) Translate(_ context.Context, texts []string, _, target string) ([]string, error) {
	out := make([]string, len(texts))
	for i, text := range texts {
		if i == c.blankIdx {
			out[i] = "   "
			continue
		}
		out[i] = "[" + target + "] " + text
	}
	return out, nil
}

func TestBlankUpstreamTranslationKeepsOriginalAndDoesNotPoisonCache(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewTranslationService(repo, blankAtIndexClient{blankIdx: 0})
	in := fullEvent(1)
	got := svc.TranslateEvent(context.Background(), "en", in)
	if got.Title != in.Title {
		t.Errorf("blank title must keep original, got %q", got.Title)
	}
	if got.Description != "[en] Descripció" {
		t.Errorf("non-blank sibling fields still translated, got %q", got.Description)
	}
	if repo.Saved() != 0 {
		t.Errorf("saved = %d, want 0 so incomplete translation is not cached", repo.Saved())
	}

	qGot := svc.TranslateTestQuestions(context.Background(), "en", []preference_model.TestQuestion{
		{EventID: 2, Title: "Festa", Description: "Desc"},
	})
	svc.waitBackground()
	if qGot[0].Title != "Festa" || repo.Saved() != 0 {
		t.Errorf("test question blank guard: got = %+v, saved = %d", qGot[0], repo.Saved())
	}
}

func TestPartialQuestionCachePreservedWhenFullUpgradeFailsOrIsCapped(t *testing.T) {
	ev := fullEvent(7)
	repo := &fakeRepo{data: map[int]translation_repository.Translation{
		7: {
			Title:       "[en] Títol",
			Description: "[en] Descripció",
			SourceHash:  questionSourceHash(ev.Title, ev.Description),
		},
	}}

	// When the upstream translator fails, TranslateEvent still reuses the valid 2-field cached title/description.
	svcFail := NewTranslationService(repo, &translate_client.FakeClient{Err: errors.New("timeout")})
	got := svcFail.TranslateEvent(context.Background(), "en", ev)
	if got.Title != "[en] Títol" || got.Description != "[en] Descripció" {
		t.Errorf("expected cached title/description fallback on error, got %+v", got)
	}
	if got.Schedule != ev.Schedule {
		t.Errorf("uncached field should keep original, got %q", got.Schedule)
	}

	// TranslateEvents immediately returns the valid 2-field cached title/description even when beyond maxEnqueuePerRequest.
	in := make([]event_model.Event, maxEnqueuePerRequest+1)
	for i := 0; i < maxEnqueuePerRequest; i++ {
		in[i] = event(100+i, "Altre", "")
	}
	in[maxEnqueuePerRequest] = ev
	svcCap := NewTranslationService(repo, &translate_client.FakeClient{})
	gotList := svcCap.TranslateEvents(context.Background(), "en", in)
	if gotList[maxEnqueuePerRequest].Title != "[en] Títol" || gotList[maxEnqueuePerRequest].Description != "[en] Descripció" {
		t.Errorf("expected cached title/description fallback when capped, got %+v", gotList[maxEnqueuePerRequest])
	}
	svcCap.waitBackground()

	// When included within the enqueue cap, TranslateEvents preserves the partial cache on the first call and upgrades to 6 fields in background.
	gotPartialFirst := svcCap.TranslateEvents(context.Background(), "en", []event_model.Event{ev})
	if gotPartialFirst[0].Title != "[en] Títol" || gotPartialFirst[0].Description != "[en] Descripció" {
		t.Errorf("expected cached title/description before background upgrade, got %+v", gotPartialFirst[0])
	}
	svcCap.waitBackground()
	gotFull := svcCap.TranslateEvents(context.Background(), "en", []event_model.Event{ev})
	if gotFull[0].Title != "[en] Títol" || gotFull[0].Schedule != "[en] De dimarts a diumenge, de 10 a 19 h" {
		t.Errorf("expected full 6-field upgrade after background fill, got %+v", gotFull[0])
	}
}

func TestTranslateNotifications_CatalanDoesNotTranslate(t *testing.T) {
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(&fakeRepo{}, client)
	in := []notification_model.Notification{
		{ID: 1, Event: pgtype.Int4{Int32: 10, Valid: true}, EventTitle: "Concert de Jazz"},
	}
	got := svc.TranslateNotifications(context.Background(), "ca", in)
	if got[0].EventTitle != "Concert de Jazz" || client.Calls() != 0 {
		t.Errorf("got = %+v, calls = %d", got, client.Calls())
	}
}

func TestTranslateNotifications_CacheMissDeduplicatesAndCaches(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := []notification_model.Notification{
		{ID: 1, Event: pgtype.Int4{Int32: 10, Valid: true}, EventTitle: "Concert de Jazz"},
		{ID: 2, Event: pgtype.Int4{Int32: 10, Valid: true}, EventTitle: "Concert de Jazz"},
		{ID: 3, Event: pgtype.Int4{Int32: 20, Valid: true}, EventTitle: "Exposició Miró"},
		{ID: 4, FriendUsername: "anna", Text: "anna ha acceptat la teva sol·licitud d'amistat"},
	}

	got := svc.TranslateNotifications(context.Background(), "es", in)
	if got[0].EventTitle != "[es] Concert de Jazz" || got[1].EventTitle != "[es] Concert de Jazz" {
		t.Errorf("shared event notifications = %q / %q", got[0].EventTitle, got[1].EventTitle)
	}
	if got[2].EventTitle != "[es] Exposició Miró" {
		t.Errorf("got[2].EventTitle = %q", got[2].EventTitle)
	}
	if got[3].EventTitle != "" {
		t.Errorf("friend-only notification should keep empty EventTitle, got %q", got[3].EventTitle)
	}
	if in[0].EventTitle != "Concert de Jazz" {
		t.Error("input slice must not be modified")
	}
	if client.Calls() != 1 || client.LastBatch() != 2 || repo.saved != 2 {
		t.Errorf("calls = %d, lastBatch = %d, saved = %d, want 1, 2, 2", client.Calls(), client.LastBatch(), repo.saved)
	}

	// Second call hits EventTranslations cache without calling upstream translator again.
	got2 := svc.TranslateNotifications(context.Background(), "es", in)
	if got2[0].EventTitle != "[es] Concert de Jazz" || got2[2].EventTitle != "[es] Exposició Miró" || client.Calls() != 1 {
		t.Errorf("cache hit: got = %+v, calls = %d", got2, client.Calls())
	}
}

func TestTranslateNotifications_ReusesFullEventCacheWithoutOverwriting(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	full := fullEvent(42)
	svc.TranslateEvent(context.Background(), "en", full)
	callsBefore := client.Calls()
	savedBefore := repo.saved

	got := svc.TranslateNotifications(context.Background(), "en", []notification_model.Notification{
		{ID: 1, Event: pgtype.Int4{Int32: 42, Valid: true}, EventTitle: full.Title},
	})
	if got[0].EventTitle != "[en] Títol" {
		t.Errorf("got[0].EventTitle = %q, want %q", got[0].EventTitle, "[en] Títol")
	}
	if client.Calls() != callsBefore || repo.saved != savedBefore {
		t.Errorf("expected full cache reuse without overwrite: calls %d->%d, saved %d->%d", callsBefore, client.Calls(), savedBefore, repo.saved)
	}
	if repo.data[42].Schedule != "[en] De dimarts a diumenge, de 10 a 19 h" {
		t.Errorf("full event cached fields must remain intact, got %+v", repo.data[42])
	}
}

func TestTranslateNotifications_FallbackToOriginalOnErrorAndBlank(t *testing.T) {
	tests := []struct {
		name   string
		client translate_client.Client
	}{
		{"client error", &translate_client.FakeClient{Err: errors.New("translator down")}},
		{"client disabled", &translate_client.FakeClient{Err: translate_client.ErrDisabled}},
		{"blank upstream translation", blankAtIndexClient{blankIdx: 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := NewTranslationService(repo, tt.client)
			in := []notification_model.Notification{
				{ID: 1, Event: pgtype.Int4{Int32: 9, Valid: true}, EventTitle: "Festa Major"},
			}
			got := svc.TranslateNotifications(context.Background(), "en", in)
			if got[0].EventTitle != "Festa Major" || repo.saved != 0 {
				t.Errorf("got = %+v, saved = %d, want original title and 0 saves", got[0], repo.saved)
			}
		})
	}
}

func TestTranslateNotifications_TitleOnlyCacheUpgradesInTranslateEvent(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	ev := fullEvent(55)

	// Notification caches a title-only row first.
	notifs := svc.TranslateNotifications(context.Background(), "es", []notification_model.Notification{
		{ID: 1, Event: pgtype.Int4{Int32: 55, Valid: true}, EventTitle: ev.Title},
	})
	if notifs[0].EventTitle != "[es] Títol" || repo.saved != 1 {
		t.Fatalf("unexpected notification translation: %+v, saved = %d", notifs[0], repo.saved)
	}

	// If full event upgrade fails, TranslateEvent still reuses the cached title.
	svcFail := NewTranslationService(repo, &translate_client.FakeClient{Err: errors.New("timeout")})
	fallbackEv := svcFail.TranslateEvent(context.Background(), "es", ev)
	if fallbackEv.Title != "[es] Títol" || fallbackEv.Description != ev.Description {
		t.Errorf("expected cached title fallback, got %+v", fallbackEv)
	}

	// When the translator succeeds, TranslateEvent upgrades the row to all 6 fields.
	fullEv := svc.TranslateEvent(context.Background(), "es", ev)
	if fullEv.Title != "[es] Títol" || fullEv.Schedule != "[es] De dimarts a diumenge, de 10 a 19 h" {
		t.Errorf("expected full 6-field upgrade, got %+v", fullEv)
	}
}

func TestTranslateNotifications_ReadErrorSkipsCacheWrite(t *testing.T) {
	repo := &fakeRepo{getErr: errors.New("db read timeout")}
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)

	got := svc.TranslateNotifications(context.Background(), "es", []notification_model.Notification{
		{ID: 1, Event: pgtype.Int4{Int32: 77, Valid: true}, EventTitle: "Concert al Parc"},
	})
	if got[0].EventTitle != "[es] Concert al Parc" {
		t.Errorf("expected translated title despite cache read error, got %q", got[0].EventTitle)
	}
	if repo.saved != 0 {
		t.Errorf("expected 0 SaveTranslation calls when GetTranslations fails, got %d", repo.saved)
	}
}

func TestTranslateNotifications_AdministracioTranslatesFullTextAndCaches(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)

	adminWithEvent := "El teu esdeveniment Concert de Jazz s'ha retirat per moderació. Motiu: Contingut promocional"
	adminWithoutEvent := "Avís de moderació. Motiu: Comportament inadequat"
	levelText := `Has assolit el nivell "Explorador/a". Enhorabona!`
	friendReqText := "anna t'ha enviat una sol·licitud d'amistat."

	in := []notification_model.Notification{
		{
			ID:         1,
			TypeName:   notification_model.AdminTypeName,
			Action:     notification_model.ActionModeration,
			Event:      pgtype.Int4{Int32: 10, Valid: true},
			EventTitle: "Concert de Jazz",
			Text:       adminWithEvent,
		},
		{
			ID:         2,
			TypeName:   notification_model.AdminTypeName,
			Action:     notification_model.ActionModeration,
			Event:      pgtype.Int4{Int32: 10, Valid: true},
			EventTitle: "Concert de Jazz",
			Text:       adminWithEvent,
		},
		{
			ID:       3,
			TypeName: notification_model.AdminTypeName,
			Text:     adminWithoutEvent,
		},
		{
			ID:       4,
			TypeName: "Nivell",
			Action:   notification_model.ActionLevelUp,
			Text:     levelText,
		},
		{
			ID:             5,
			TypeName:       notification_model.FriendRequestTypeName,
			Action:         notification_model.ActionFriendRequest,
			FriendUsername: "anna",
			Text:           friendReqText,
		},
	}

	// Catalan keeps original texts with zero upstream calls.
	ca := svc.TranslateNotifications(context.Background(), "ca", in)
	if ca[0].Text != adminWithEvent || ca[0].EventTitle != "Concert de Jazz" || client.Calls() != 0 {
		t.Fatalf("catalan should not translate: got=%+v calls=%d", ca[0], client.Calls())
	}

	got := svc.TranslateNotifications(context.Background(), "en", in)
	if got[0].EventTitle != "[en] Concert de Jazz" || got[0].Text != "[en] "+adminWithEvent {
		t.Errorf("got[0] = %+v", got[0])
	}
	if got[1].EventTitle != "[en] Concert de Jazz" || got[1].Text != "[en] "+adminWithEvent {
		t.Errorf("got[1] (deduplicated) = %+v", got[1])
	}
	if got[2].EventTitle != "" || got[2].Text != "[en] "+adminWithoutEvent {
		t.Errorf("got[2] (admin without event) = %+v", got[2])
	}
	// The fixed texts are written in the language of the user without calling the translator (Taiga #395).
	if want := `You reached the "Explorador/a" level. Congratulations!`; got[3].Text != want {
		t.Errorf("Nivell text = %q, want %q", got[3].Text, want)
	}
	if want := "anna sent you a friend request."; got[4].Text != want {
		t.Errorf("SolicitudAmistat text = %q, want %q", got[4].Text, want)
	}
	if in[0].Text != adminWithEvent {
		t.Error("input slice must not be modified")
	}
	// 1 call for event title + 1 call for the 2 deduplicated Administracio texts = 2 calls.
	if client.Calls() != 2 || client.LastBatch() != 2 {
		t.Errorf("calls = %d (want 2), lastBatch = %d (want 2)", client.Calls(), client.LastBatch())
	}

	// Second call in same language hits both EventTranslations cache and in-memory text cache.
	got2 := svc.TranslateNotifications(context.Background(), "en", in)
	if got2[0].EventTitle != "[en] Concert de Jazz" || got2[0].Text != "[en] "+adminWithEvent || got2[2].Text != "[en] "+adminWithoutEvent {
		t.Errorf("cache hit mismatch: got2 = %+v", got2)
	}
	if client.Calls() != 2 {
		t.Errorf("expected cache hit with 0 extra translator calls, got total calls = %d", client.Calls())
	}

	// Different target language translates independently and does not collide in cache.
	gotES := svc.TranslateNotifications(context.Background(), "es", []notification_model.Notification{in[2]})
	if gotES[0].Text != "[es] "+adminWithoutEvent {
		t.Errorf("es translation = %q, want %q", gotES[0].Text, "[es] "+adminWithoutEvent)
	}
	if client.Calls() != 3 {
		t.Errorf("expected 3 total calls after es miss, got %d", client.Calls())
	}
}

func TestTranslateNotifications_AdministracioFallbackOnErrorAndBlank(t *testing.T) {
	origText := "El teu esdeveniment Taller s'ha retirat per moderació. Motiu: Duplicat"
	tests := []struct {
		name   string
		client translate_client.Client
	}{
		{"client error", &translate_client.FakeClient{Err: errors.New("translator down")}},
		{"client disabled", &translate_client.FakeClient{Err: translate_client.ErrDisabled}},
		{"blank upstream translation", blankAtIndexClient{blankIdx: 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewTranslationService(&fakeRepo{}, tt.client)
			in := []notification_model.Notification{
				{
					ID:       1,
					TypeName: notification_model.AdminTypeName,
					Action:   notification_model.ActionModeration,
					Text:     origText,
				},
			}
			got := svc.TranslateNotifications(context.Background(), "es", in)
			if got[0].Text != origText {
				t.Errorf("got Text = %q, want original %q", got[0].Text, origText)
			}
			if _, cached := svc.getCachedText("es", textSourceHash(origText)); cached {
				t.Error("failed or blank translation must not be cached")
			}
		})
	}
}

func TestListMapAndTestQuestionsDoNotBlockOnSlowTranslator(t *testing.T) {
	cachedEv := event(1, "Concert", "Música")
	repo := &fakeRepo{data: map[int]translation_repository.Translation{
		1: {Title: "[es] Concert", Description: "[es] Música", SourceHash: sourceHash(&cachedEv)},
	}}
	client := &translate_client.FakeClient{Delay: 250 * time.Millisecond}
	svc := NewTranslationService(repo, client)

	start := time.Now()
	gotEvents := svc.TranslateEvents(context.Background(), "es", []event_model.Event{
		cachedEv,
		event(2, "Teatre", "Obra"),
	})
	if elapsed := time.Since(start); elapsed >= 150*time.Millisecond {
		t.Fatalf("TranslateEvents blocked for %v on slow translator", elapsed)
	}
	if gotEvents[0].Title != "[es] Concert" || gotEvents[1].Title != "Teatre" {
		t.Errorf("TranslateEvents = %+v", gotEvents)
	}

	start = time.Now()
	gotMap := svc.TranslateMapEvents(context.Background(), "es", []event_model.MapEvent{
		{Event: cachedEv},
		{Event: event(3, "Exposició", "Art")},
	})
	if elapsed := time.Since(start); elapsed >= 150*time.Millisecond {
		t.Fatalf("TranslateMapEvents blocked for %v on slow translator", elapsed)
	}
	if gotMap[0].Title != "[es] Concert" || gotMap[1].Title != "Exposició" {
		t.Errorf("TranslateMapEvents = %+v", gotMap)
	}

	start = time.Now()
	gotQuestions := svc.TranslateTestQuestions(context.Background(), "es", []preference_model.TestQuestion{
		{EventID: 1, Title: "Concert", Description: "Música"},
		{EventID: 4, Title: "Dansa", Description: "Espectacle"},
	})
	if elapsed := time.Since(start); elapsed >= 150*time.Millisecond {
		t.Fatalf("TranslateTestQuestions blocked for %v on slow translator", elapsed)
	}
	if gotQuestions[0].Title != "[es] Concert" || gotQuestions[1].Title != "Dansa" {
		t.Errorf("TranslateTestQuestions = %+v", gotQuestions)
	}

	// Background workers populate the cache so subsequent requests get instant cache hits.
	svc.waitBackground()
	callsAfterWarm := client.Calls()
	if repo.Saved() != 3 {
		t.Errorf("saved = %d, want 3 (events 2, 3, and question 4)", repo.Saved())
	}

	gotEvents2 := svc.TranslateEvents(context.Background(), "es", []event_model.Event{event(2, "Teatre", "Obra")})
	gotMap2 := svc.TranslateMapEvents(context.Background(), "es", []event_model.MapEvent{{Event: event(3, "Exposició", "Art")}})
	gotQuestions2 := svc.TranslateTestQuestions(context.Background(), "es", []preference_model.TestQuestion{{EventID: 4, Title: "Dansa", Description: "Espectacle"}})
	if gotEvents2[0].Title != "[es] Teatre" || gotMap2[0].Title != "[es] Exposició" || gotQuestions2[0].Title != "[es] Dansa" {
		t.Errorf("expected cached translations after background fill: events=%+v map=%+v q=%+v", gotEvents2, gotMap2, gotQuestions2)
	}
	if client.Calls() != callsAfterWarm {
		t.Errorf("cached follow-up calls should not invoke translator: %d -> %d", callsAfterWarm, client.Calls())
	}
}

func TestBackgroundDeduplicatesConcurrentRequests(t *testing.T) {
	repo := &fakeRepo{}
	client := &translate_client.FakeClient{Delay: 50 * time.Millisecond}
	svc := NewTranslationService(repo, client)

	ev := event(10, "Concert", "Descripció")
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.TranslateEvents(context.Background(), "es", []event_model.Event{ev})
		}()
	}
	wg.Wait()
	svc.waitBackground()

	if client.Calls() != 1 || repo.Saved() != 1 {
		t.Errorf("expected deduplicated background translation: calls = %d, saved = %d, want 1 and 1", client.Calls(), repo.Saved())
	}
}

func TestWarmEventsSkipsAlreadyCachedAndTranslatesAllTargetLanguages(t *testing.T) {
	ev1 := fullEvent(1)
	ev2 := fullEvent(2)
	repo := &multiLangRepo{
		data: map[string]map[int]translation_repository.Translation{
			"es": {
				1: {
					Title:       "[es] Títol",
					Subtitle:    "[es] Subtítol",
					Description: "[es] Descripció",
					Schedule:    "[es] De dimarts a diumenge, de 10 a 19 h",
					Tickets:     "[es] Entrada gratuïta amb reserva prèvia",
					URLNames:    "[es] Web oficial,[es] Compra d'entrades",
					SourceHash:  sourceHash(&ev1),
				},
			},
		},
	}
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)

	svc.WarmEvents(context.Background(), []event_model.Event{ev1, ev2})
	svc.waitBackground()

	// es already had ev1 cached (so only ev2 saved); en had neither (so ev1 and ev2 saved) => 3 saves total.
	repo.mu.Lock()
	saved := repo.saved
	es2 := repo.data["es"][2]
	en1 := repo.data["en"][1]
	en2 := repo.data["en"][2]
	repo.mu.Unlock()
	if saved != 3 {
		t.Fatalf("saved = %d, want 3", saved)
	}
	if es2.Title != "[es] Títol" || en1.Title != "[en] Títol" || en2.Title != "[en] Títol" {
		t.Errorf("unexpected warmed translations: es2=%+v en1=%+v en2=%+v", es2, en1, en2)
	}

	// Second WarmEvents with same events is a no-op (zero extra translator calls).
	callsBefore := client.Calls()
	svc.WarmEvents(context.Background(), []event_model.Event{ev1, ev2})
	svc.waitBackground()
	if client.Calls() != callsBefore {
		t.Errorf("expected 0 extra calls when already cached, got %d -> %d", callsBefore, client.Calls())
	}
}

func TestDisabledTranslatorDrainsBackgroundQueue(t *testing.T) {
	repo := &fakeRepo{}
	client := &translate_client.FakeClient{Err: translate_client.ErrDisabled}
	svc := NewTranslationService(repo, client)

	in := make([]event_model.Event, 20)
	for i := range in {
		in[i] = event(i+1, "Títol", "Desc")
	}
	svc.TranslateEvents(context.Background(), "es", in)
	svc.waitBackground()

	if repo.Saved() != 0 {
		t.Errorf("saved = %d, want 0", repo.Saved())
	}
	// Once ErrDisabled is observed, pending batches are cleared instead of calling Translate for every batch.
	if client.Calls() > maxBGWorkers {
		t.Errorf("expected background queue drain on ErrDisabled (calls <= %d), got %d", maxBGWorkers, client.Calls())
	}
}

func TestBackgroundQuestionDoesNotOverwriteFullEventTranslation(t *testing.T) {
	ev := fullEvent(42)
	repo := &fakeRepo{}
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)

	// Pre-store full 6-field translation before question job runs.
	svc.TranslateEvent(context.Background(), "es", ev)
	callsAfterFull := client.Calls()
	savedAfterFull := repo.Saved()

	// Directly enqueue a question job as if it were queued just before the full translation landed.
	svc.enqueueQuestions("es", []preference_model.TestQuestion{{EventID: 42, Title: ev.Title, Description: ev.Description}}, true)
	svc.waitBackground()

	if client.Calls() != callsAfterFull || repo.Saved() != savedAfterFull {
		t.Errorf("background question worker must skip already-translated event: calls %d->%d, saved %d->%d", callsAfterFull, client.Calls(), savedAfterFull, repo.Saved())
	}
	repo.mu.Lock()
	schedule := repo.data[42].Schedule
	repo.mu.Unlock()
	if schedule != "[es] De dimarts a diumenge, de 10 a 19 h" {
		t.Errorf("full event translation must remain intact, got schedule %q", schedule)
	}
}

func TestConcurrentQuestionDoesNotClobberFullEventTranslation(t *testing.T) {
	ev := fullEvent(7)
	q := preference_model.TestQuestion{EventID: ev.ID, Title: ev.Title, Description: ev.Description}
	for range 20 {
		repo := &fakeRepo{}
		svc := NewTranslationService(repo, &translate_client.FakeClient{Delay: 8 * time.Millisecond})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			svc.TranslateEvent(context.Background(), "es", ev)
		}()
		go func() {
			defer wg.Done()
			question := q
			_ = svc.translateQuestionBatch(context.Background(), context.Background(), "es", []*preference_model.TestQuestion{&question})
		}()
		wg.Wait()

		repo.mu.Lock()
		got := repo.data[ev.ID]
		repo.mu.Unlock()
		if got.Schedule != "[es] De dimarts a diumenge, de 10 a 19 h" || got.Tickets == "" || got.SourceHash != sourceHash(&ev) {
			t.Fatalf("question translation clobbered the full event row: %+v", got)
		}
	}
}

func TestBackgroundBackoffAndLowQueueDropOnTranslatorErrors(t *testing.T) {
	sleeps := make(chan time.Duration, 64)
	old := bgSleep
	bgSleep = func(d time.Duration) { sleeps <- d }
	defer func() { bgSleep = old }()

	client := &translate_client.FakeClient{Err: errors.New("upstream down")}
	svc := NewTranslationService(&fakeRepo{}, client)
	in := make([]event_model.Event, 60)
	for i := range in {
		in[i] = event(i+1, "Títol", "Desc")
	}
	svc.enqueueEvents("es", in, false)
	svc.waitBackground()
	close(sleeps)

	var got []time.Duration
	for d := range sleeps {
		got = append(got, d)
	}
	if len(got) == 0 || got[0] != bgBackoffBase {
		t.Fatalf("expected first backoff %v, got %v", bgBackoffBase, got)
	}
	for _, d := range got {
		if d < bgBackoffBase || d > bgBackoffMax {
			t.Errorf("backoff %v out of range", d)
		}
	}
	// 60 queued events = 20 batches; the drop after consecutive failures must stop the churn well before that.
	if client.Calls() >= 20 {
		t.Errorf("low queue was not dropped: %d translator calls", client.Calls())
	}
}

func TestTranslateNotificationsTimeoutEnqueuesTitleFill(t *testing.T) {
	old := translateTimeout
	translateTimeout = 20 * time.Millisecond
	defer func() { translateTimeout = old }()
	repo := &fakeRepo{}
	svc := NewTranslationService(repo, &translate_client.FakeClient{Delay: 80 * time.Millisecond})
	in := []notification_model.Notification{{Event: pgtype.Int4{Int32: 7, Valid: true}, EventTitle: "Concert"}}

	got := svc.TranslateNotifications(context.Background(), "es", in)
	if got[0].EventTitle != "Concert" {
		t.Fatalf("timed-out title should stay Catalan, got %q", got[0].EventTitle)
	}
	svc.waitBackground()
	if repo.Saved() != 1 {
		t.Fatalf("background fill saved = %d, want 1", repo.Saved())
	}
	if got := svc.TranslateNotifications(context.Background(), "es", in); got[0].EventTitle != "[es] Concert" {
		t.Errorf("second call should hit cache, got %q", got[0].EventTitle)
	}
}

// Taiga #395: the reminders and the recommendations say the translated title and schedule, in the language of the user.
func TestTranslateNotifications_TranslatesTitleAndScheduleAndWritesTheText(t *testing.T) {
	repo, client := &fakeRepo{}, &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)
	in := []notification_model.Notification{{
		ID:            1,
		TypeName:      "Recordatori",
		Action:        notification_model.ActionReminder,
		Event:         pgtype.Int4{Int32: 10, Valid: true},
		EventTitle:    "Concert de Jazz",
		EventSchedule: "Dissabte, de 18 a 20 h",
		Text:          "Concert de Jazz comença aviat. No hi faltis!",
	}}

	got := svc.TranslateNotifications(context.Background(), "es", in)
	if got[0].EventTitle != "[es] Concert de Jazz" || got[0].EventSchedule != "[es] Dissabte, de 18 a 20 h" {
		t.Errorf("event fields = %q / %q", got[0].EventTitle, got[0].EventSchedule)
	}
	if want := "[es] Concert de Jazz empieza pronto. ¡No te lo pierdas! Horario: [es] Dissabte, de 18 a 20 h"; got[0].Text != want {
		t.Errorf("text = %q, want %q", got[0].Text, want)
	}
	if client.Calls() != 1 || client.LastBatch() != 2 {
		t.Errorf("calls = %d, lastBatch = %d, want 1 call with title and schedule", client.Calls(), client.LastBatch())
	}
	row := repo.data[10]
	if row.Title != "[es] Concert de Jazz" || row.Schedule != "[es] Dissabte, de 18 a 20 h" ||
		row.SourceHash != notificationSourceHash("Concert de Jazz", "Dissabte, de 18 a 20 h") {
		t.Errorf("cached row = %+v", row)
	}

	// Catalan does not call the translator but also says the schedule.
	ca := svc.TranslateNotifications(context.Background(), "ca", in)
	if want := "Concert de Jazz comença aviat. No hi faltis! Horari: Dissabte, de 18 a 20 h"; ca[0].Text != want {
		t.Errorf("ca text = %q, want %q", ca[0].Text, want)
	}
	if client.Calls() != 1 {
		t.Errorf("catalan called the translator: calls = %d", client.Calls())
	}
}

// A Gencat event warmed at ingestion has a full cached row: the inbox reads its title and schedule without waiting.
func TestTranslateNotifications_ReadsTitleAndScheduleFromTheFullEventCache(t *testing.T) {
	full := fullEvent(42)
	repo := &fakeRepo{data: map[int]translation_repository.Translation{
		42: {Title: "[en] Títol", Description: "[en] Descripció", Schedule: "[en] De dimarts a diumenge, de 10 a 19 h", SourceHash: sourceHash(&full)},
	}}
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)

	got := svc.TranslateNotifications(context.Background(), "en", []notification_model.Notification{{
		ID: 1, TypeName: "Recomanacio", Event: pgtype.Int4{Int32: 42, Valid: true}, EventTitle: full.Title, EventSchedule: full.Schedule,
	}})
	if want := "[en] Títol might interest you, take a look! Schedule: [en] De dimarts a diumenge, de 10 a 19 h"; got[0].Text != want {
		t.Errorf("text = %q, want %q", got[0].Text, want)
	}
	if client.Calls() != 0 || repo.Saved() != 0 {
		t.Errorf("calls = %d, saved = %d, want a cache hit", client.Calls(), repo.Saved())
	}
}

// A row that only has the title (an older notification or the interest test) gets the schedule merged in, keeping
// its fields and its SourceHash.
func TestTranslateNotifications_MergesTheScheduleIntoAPartialRow(t *testing.T) {
	q := event(5, "Exposició", "Obres de Miró")
	repo := &fakeRepo{data: map[int]translation_repository.Translation{
		5: {Title: "[en] Exposició", Description: "[en] Obres de Miró", SourceHash: questionSourceHash(q.Title, q.Description)},
	}}
	client := &translate_client.FakeClient{}
	svc := NewTranslationService(repo, client)

	got := svc.TranslateNotifications(context.Background(), "en", []notification_model.Notification{{
		ID: 1, TypeName: "Recordatori", Event: pgtype.Int4{Int32: 5, Valid: true}, EventTitle: q.Title, EventSchedule: "Dijous a les 19 h",
	}})
	if got[0].EventTitle != "[en] Exposició" || got[0].EventSchedule != "[en] Dijous a les 19 h" {
		t.Errorf("event fields = %q / %q", got[0].EventTitle, got[0].EventSchedule)
	}
	if client.LastBatch() != 1 {
		t.Errorf("lastBatch = %d, want only the schedule translated", client.LastBatch())
	}
	row := repo.data[5]
	if row.Description != "[en] Obres de Miró" || row.Schedule != "[en] Dijous a les 19 h" || row.SourceHash != questionSourceHash(q.Title, q.Description) {
		t.Errorf("merged row = %+v", row)
	}
}

// A row cached by a notification is a partial translation: TranslateEvent uses its title and schedule while the
// translator is down.
func TestTranslateEvent_UsesTheNotificationRowAsPartialTranslation(t *testing.T) {
	ev := fullEvent(8)
	repo := &fakeRepo{data: map[int]translation_repository.Translation{
		8: {Title: "[es] Títol", Schedule: "[es] Horari", SourceHash: notificationSourceHash(ev.Title, ev.Schedule)},
	}}
	svc := NewTranslationService(repo, &translate_client.FakeClient{Err: errors.New("translator down")})

	got := svc.TranslateEvent(context.Background(), "es", ev)
	if got.Title != "[es] Títol" || got.Schedule != "[es] Horari" || got.Description != ev.Description {
		t.Errorf("got = %+v", got)
	}
}

// The push waits longer than a request (pushTranslateTimeout), so a slow translator still writes it in the language
// of the user, while the inbox falls back to Catalan and fills the cache in the background.
func TestTranslateNotificationsForPush_WaitsLongerThanTheInbox(t *testing.T) {
	oldInbox, oldPush := translateTimeout, pushTranslateTimeout
	translateTimeout, pushTranslateTimeout = 20*time.Millisecond, 2*time.Second
	defer func() { translateTimeout, pushTranslateTimeout = oldInbox, oldPush }()

	in := []notification_model.Notification{{
		ID: 1, TypeName: "Cancelacio", Event: pgtype.Int4{Int32: 3, Valid: true}, EventTitle: "Taller", Text: "Taller s'ha cancel·lat.",
	}}

	inboxSvc := NewTranslationService(&fakeRepo{}, &translate_client.FakeClient{Delay: 200 * time.Millisecond})
	inbox := inboxSvc.TranslateNotifications(context.Background(), "en", in)
	if inbox[0].Text != "Taller has been cancelled." {
		t.Errorf("inbox text = %q, want the fixed text in English with the original title", inbox[0].Text)
	}
	inboxSvc.waitBackground()

	repo := &fakeRepo{}
	pushSvc := NewTranslationService(repo, &translate_client.FakeClient{Delay: 200 * time.Millisecond})
	push := pushSvc.TranslateNotificationsForPush(context.Background(), "en", in)
	if push[0].Text != "[en] Taller has been cancelled." || repo.Saved() != 1 {
		t.Errorf("push text = %q, saved = %d", push[0].Text, repo.Saved())
	}
}
