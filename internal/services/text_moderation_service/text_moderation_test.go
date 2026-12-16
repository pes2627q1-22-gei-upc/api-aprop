package text_moderation_service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"api-aprop/internal/models/moderation_model"
)

func check(t *testing.T, title, description string) Result {
	t.Helper()
	result, err := NewLexicalChecker().Check(context.Background(), title, description)
	if err != nil {
		t.Fatalf("Check(%q, %q): %v", title, description, err)
	}
	return result
}

func TestLexicalCheckerWarnings(t *testing.T) {
	cases := []struct {
		name, title, description string
		category                 string
	}{
		{"sexual content", "Festa privada", "Projecció de porno a la nit", "contingut sexual"},
		{"accents and case", "VENDA DE COCAÏNA", "", "drogues"},
		{"spanish", "Quedada", "Venta de droga barata", "drogues"},
		{"leetspeak", "P0RN0 gratis", "", "contingut sexual"},
		{"repeated letters", "Concert", "aquest grup és una merdaaaa", "insults"},
		{"phrase", "Partit", "l'àrbitre és un fill de puta", "insults"},
		{"hate", "Trobada", "Heil Hitler a tothom", "violència o odi"},
		{"threat", "Avís", "Us matarem a tots", "violència o odi"},
		{"weapons", "Fira", "Venda d'armes de foc", "armes"},
		{"spam", "Oportunitat", "Inversió garantida, guanya diners des de casa", "estafa o spam"},
		{"english", "Party", "fuck the police", "insults"},
		{"repeated x", "Festa XXXX", "", "contingut sexual"},
		{"threat in singular", "Avís", "Et mataré", "violència o odi"},
		{"spanish insult", "Reunión", "Eres un pendejo hijueputa", "insults"},
		{"english insult", "Party", "You are a stupid cunt", "insults"},
		{"catalan scam", "Oportunitat", "Dobla els teus estalvis en una setmana", "estafa o spam"},
		{"weapon with a space", "Venc", "un AK 47", "armes"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := check(t, c.title, c.description)
			if !got.Warning || got.Score < WarningThreshold || got.Score > 1 || !strings.Contains(got.Reason, c.category) {
				t.Fatalf("Check = %+v, want a warning of %q", got, c.category)
			}
		})
	}
}

func TestLexicalCheckerHarmlessTexts(t *testing.T) {
	cases := []struct{ title, description string }{
		{"Coca de llardons per Sant Joan", "Tast de coques i cava a la plaça"},
		{"Taller de computadores", "Aprèn a muntar el teu ordinador"},
		{"Concert de música clàssica", "L'orquestra interpreta Mozart i Beethoven. Entrada lliure."},
		{"Fira del porro", "Mercat de porros, cebes i calçots de l'horta"},
		{"Cursa popular 2026", "10 km per Collserola, sortida a les 9:00. Dorsal 4733."},
		{"Exposició", "Escultures de marbre i pintures del segle XIX"},
		{"Xerrada", "Un crack de la cuina ens ensenya receptes"},
		{"Sopar de germanor", "Amb la col·laboració de l'Ajuntament"},
		{"Excursió", "Visitarem Matarò i Calella"},
		{"Fiesta de Fin de Año", "Taller de jota aragonesa con María"},
		{"Concert de fagot", "Amb retard d'una hora. Desgraciadament no hi ha aparcament."},
		{"Paintball", "Ens matarem de riure"},
		{"Memòria històrica", "Exposició sobre les víctimes del nazisme"},
		{"Caga tió", "Porteu el tió i la manta. Pinche de cocina y hierbas aromáticas."},
		{"Sala X", "Promoció 3 x 2 en entrades"},
		{"", ""},
	}
	for _, c := range cases {
		if got := check(t, c.title, c.description); got.Warning || got.Reason != "" || got.Score != 0 {
			t.Errorf("Check(%q, %q) = %+v, want no warning", c.title, c.description, got)
		}
	}
}

// TestEveryTermMatchesItself guards against terms that the normalization of the text can never produce.
func TestEveryTermMatchesItself(t *testing.T) {
	for _, cat := range categories {
		for _, term := range cat.terms {
			text := strings.TrimSuffix(term, "*")
			if got := check(t, "", text); !strings.Contains(got.Reason, cat.name) {
				t.Errorf("term %q of %q does not match itself: %+v", term, cat.name, got)
			}
		}
	}
}

func TestLexicalCheckerScore(t *testing.T) {
	low := check(t, "Concert", "és una merda")
	high := check(t, "Concert", "és una merda, imbècil, fill de puta")
	if low.Score != 0.6 || high.Score <= low.Score || high.Score > 1 {
		t.Fatalf("scores = %v and %v, want 0.6 and more with more terms", low.Score, high.Score)
	}
	several := check(t, "Festa", "porno i cocaïna")
	if !strings.Contains(several.Reason, "contingut sexual") || !strings.Contains(several.Reason, "drogues") {
		t.Fatalf("reason = %q, want both categories", several.Reason)
	}
	// Spam warns, but with less priority than sexual content
	spam := check(t, "Oferta", "viagra")
	sexual := check(t, "Oferta", "porno")
	if !spam.Warning || spam.Score >= sexual.Score {
		t.Fatalf("spam %+v, sexual %+v; want spam to warn with a lower score", spam, sexual)
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string][]string{
		"P0rn0!":             {"porno"},
		"m3rd4 2026":         {"merda", "2026"},
		"AK47":               {"ak47"},
		"AK 47":              {"ak", "47"},
		"XXXX i xxx":         {"xxx", "i", "xxx"},
		"Col·laboració":      {"collaboracio"},
		"Coño":               {"coño"},
		"merdaaaa, guaaau":   {"merda", "guau"},
		"$exe expl1cit":      {"sexe", "explicit"},
		"l'àrbitre i l'@rma": {"l", "arbitre", "i", "l", "arma"},
	}
	for text, want := range cases {
		if got := normalize(text); !slices.Equal(got, want) {
			t.Errorf("normalize(%q) = %q, want %q", text, got, want)
		}
	}
}

type fakeStore struct {
	unchecked []moderation_model.EventText
	stored    map[int]moderation_model.TextModeration
	setErr    error
	lists     int
}

func (f *fakeStore) SetTextModeration(_ context.Context, id int, result moderation_model.TextModeration) error {
	if f.setErr != nil {
		return f.setErr
	}
	if f.stored == nil {
		f.stored = map[int]moderation_model.TextModeration{}
	}
	f.stored[id] = result
	// Once checked, the event is no longer unchecked
	f.unchecked = slices.DeleteFunc(f.unchecked, func(e moderation_model.EventText) bool { return e.ID == id })
	return nil
}

func (f *fakeStore) ListUncheckedTexts(_ context.Context, limit int) ([]moderation_model.EventText, error) {
	f.lists++
	return slices.Clone(f.unchecked[:min(limit, len(f.unchecked))]), nil
}

func TestModeratorStoresTheResult(t *testing.T) {
	store := &fakeStore{}
	m := NewModerator(NewLexicalChecker(), store)
	if err := m.Moderate(context.Background(), 3, "Festa", "venda de cocaïna"); err != nil {
		t.Fatal(err)
	}
	if err := m.Moderate(context.Background(), 4, "Concert", "Música en directe"); err != nil {
		t.Fatal(err)
	}
	if got := store.stored[3]; !got.Warning || !strings.Contains(got.Reason, "drogues") {
		t.Fatalf("stored for 3 = %+v, want a drugs warning", got)
	}
	if got, ok := store.stored[4]; !ok || got.Warning {
		t.Fatalf("stored for 4 = %+v (%v), want a result without warning", got, ok)
	}
	store.setErr = errors.New("db down")
	if err := m.Moderate(context.Background(), 5, "x", "y"); err == nil {
		t.Fatal("want the store error")
	}
}

func TestBackfillChecksEveryUncheckedEvent(t *testing.T) {
	store := &fakeStore{}
	total := BackfillBatchSize + 3
	for i := 1; i <= total; i++ {
		description := "Concert al parc"
		if i%50 == 0 {
			description = "Festa amb porno"
		}
		store.unchecked = append(store.unchecked, moderation_model.EventText{ID: i, Title: fmt.Sprintf("Esdeveniment %d", i), Description: description})
	}
	checked, err := NewModerator(NewLexicalChecker(), store).Backfill(context.Background())
	if err != nil || checked != total || len(store.stored) != total || len(store.unchecked) != 0 {
		t.Fatalf("Backfill = %d, %v; stored %d, unchecked %d", checked, err, len(store.stored), len(store.unchecked))
	}
	if !store.stored[50].Warning || !store.stored[100].Warning || store.stored[1].Warning {
		t.Fatal("the warnings were not stored for the right events")
	}
	if store.lists != 2 {
		t.Fatalf("listed %d times, want 2 batches", store.lists)
	}
}

type failingChecker struct{ failures map[string]bool }

func (f failingChecker) Check(_ context.Context, title, _ string) (Result, error) {
	if f.failures[title] || f.failures["*"] {
		return Result{}, errors.New("model down")
	}
	return Result{}, nil
}

func TestBackfillSkipsFailuresAndStopsWhenTheCheckerIsDown(t *testing.T) {
	newStore := func() *fakeStore {
		store := &fakeStore{}
		for i := 1; i <= BackfillBatchSize+3; i++ {
			store.unchecked = append(store.unchecked, moderation_model.EventText{ID: i, Title: fmt.Sprint(i)})
		}
		return store
	}
	store := newStore()
	checked, err := NewModerator(failingChecker{map[string]bool{"1": true}}, store).Backfill(context.Background())
	if err == nil || checked != BackfillBatchSize-1 || store.lists != 1 || store.unchecked[0].ID != 1 {
		t.Fatalf("Backfill = %d, %v with %d lists; want the rest of the batch checked and event 1 left", checked, err, store.lists)
	}
	store = newStore()
	checked, err = NewModerator(failingChecker{map[string]bool{"*": true}}, store).Backfill(context.Background())
	if err == nil || checked != 0 || strings.Count(err.Error(), "model down") != maxBackfillFailures {
		t.Fatalf("Backfill = %d, %v; want it to stop after %d failures", checked, err, maxBackfillFailures)
	}
}
