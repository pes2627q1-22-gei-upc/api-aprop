package notification_model

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestLocalize(t *testing.T) {
	event := pgtype.Int4{Int32: 7, Valid: true}
	reminder := Notification{
		TypeName:      "Recordatori",
		Event:         event,
		EventTitle:    "Concert de Jazz",
		EventSchedule: "Dissabte, de 18 a 20 h",
		Text:          "Concert de Jazz comença aviat. No hi faltis!",
	}
	recommendation := Notification{
		TypeName:      "Recomanacio",
		Event:         event,
		EventTitle:    "Fira del Llibre",
		EventSchedule: "De dilluns a divendres\n de 10 a 14 h",
		Text:          "Fira del Llibre et pot interessar, fes-li una ullada!",
	}
	rating := Notification{TypeName: "Valoracio", Event: event, EventTitle: "Festa Major", Text: "No t'oblidis de valorar l'esdeveniment Festa Major!"}
	cancelled := Notification{TypeName: "Cancelacio", Event: event, EventTitle: "Taller", Text: "Taller s'ha cancel·lat."}
	withdrawn := Notification{TypeName: "Cancelacio", Event: event, EventTitle: "Taller", Text: "Taller s'ha retirat."}
	request := Notification{TypeName: FriendRequestTypeName, FriendUsername: "anna", Text: "anna t'ha enviat una sol·licitud d'amistat."}
	accepted := Notification{TypeName: "Social", FriendUsername: "anna", Text: "anna ha acceptat la teva sol·licitud d'amistat"}
	rejected := Notification{TypeName: "Social", FriendUsername: "anna", Text: "anna ha rebutjat la teva sol·licitud d'amistat"}
	removed := Notification{TypeName: "Social", FriendUsername: "anna", Text: "anna ha eliminat la seva amistat amb tu"}
	signup := Notification{TypeName: "Social", Event: event, FriendUsername: "anna", EventTitle: "Concert", Text: "anna s'ha apuntat a Concert"}
	unenroll := Notification{TypeName: "Social", Event: event, FriendUsername: "anna", EventTitle: "Concert", Text: "anna s'ha desapuntat de Concert"}
	level := Notification{TypeName: "Nivell", Text: `Has assolit el nivell "Explorador/a". Enhorabona!`}

	tests := []struct {
		name string
		lang string
		n    Notification
		want string
	}{
		{"reminder ca with schedule", "ca", reminder, "Concert de Jazz comença aviat. No hi faltis! Horari: Dissabte, de 18 a 20 h"},
		{"reminder es", "es", reminder, "Concert de Jazz empieza pronto. ¡No te lo pierdas! Horario: Dissabte, de 18 a 20 h"},
		{"reminder en", "en", reminder, "Concert de Jazz starts soon. Don't miss it! Schedule: Dissabte, de 18 a 20 h"},
		{"recommendation en joins schedule lines", "en", recommendation, "Fira del Llibre might interest you, take a look! Schedule: De dilluns a divendres de 10 a 14 h"},
		{"recommendation es", "es", recommendation, "Fira del Llibre te puede interesar, ¡échale un vistazo! Horario: De dilluns a divendres de 10 a 14 h"},
		{"rating ca", "ca", rating, "No t'oblidis de valorar l'esdeveniment Festa Major!"},
		{"rating en", "en", rating, "Don't forget to rate the event Festa Major!"},
		{"cancelled es", "es", cancelled, "Taller se ha cancelado."},
		{"withdrawn en", "en", withdrawn, "Taller has been withdrawn."},
		{"friend request en", "en", request, "anna sent you a friend request."},
		{"friend accepted es", "es", accepted, "anna ha aceptado tu solicitud de amistad"},
		{"friend rejected en", "en", rejected, "anna declined your friend request"},
		{"friend removed es", "es", removed, "anna ha eliminado su amistad contigo"},
		{"friend signup en", "en", signup, "anna signed up for Concert"},
		{"friend unenroll es", "es", unenroll, "anna se ha desapuntado de Concert"},
		{"level up keeps the quoted level name", "en", level, `You reached the "Explorador/a" level. Congratulations!`},
		{"level up es", "es", level, `Has alcanzado el nivel "Explorador/a". ¡Enhorabuena!`},
		{"unsupported language uses Catalan", "fr", cancelled, "Taller s'ha cancel·lat."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Localize(tt.lang, tt.n).Text; got != tt.want {
				t.Errorf("Localize(%q) = %q, want %q", tt.lang, got, tt.want)
			}
		})
	}
}

// The Catalan texts are the ones the notifications are stored with, so the inbox in Catalan does not change.
func TestLocalizeCatalanMatchesStoredTexts(t *testing.T) {
	event := pgtype.Int4{Int32: 7, Valid: true}
	for _, n := range []Notification{
		{TypeName: "Recordatori", Event: event, EventTitle: "Concert", Text: "Concert comença aviat. No hi faltis!"},
		{TypeName: "Recomanacio", Event: event, EventTitle: "Concert", Text: "Concert et pot interessar, fes-li una ullada!"},
		{TypeName: "Valoracio", Event: event, EventTitle: "Concert", Text: "No t'oblidis de valorar l'esdeveniment Concert!"},
		{TypeName: "Cancelacio", Event: event, EventTitle: "Concert", Text: "Concert s'ha cancel·lat."},
		{TypeName: "Cancelacio", Event: event, EventTitle: "Concert", Text: "Concert s'ha retirat."},
		{TypeName: FriendRequestTypeName, FriendUsername: "anna", Text: "anna t'ha enviat una sol·licitud d'amistat."},
		{TypeName: "Social", FriendUsername: "anna", Text: "anna ha acceptat la teva sol·licitud d'amistat"},
		{TypeName: "Social", FriendUsername: "anna", Text: "anna ha rebutjat la teva sol·licitud d'amistat"},
		{TypeName: "Social", FriendUsername: "anna", Text: "anna ha eliminat la seva amistat amb tu"},
		{TypeName: "Social", Event: event, FriendUsername: "anna", EventTitle: "Concert", Text: "anna s'ha apuntat a Concert"},
		{TypeName: "Social", Event: event, FriendUsername: "anna", EventTitle: "Concert", Text: "anna s'ha desapuntat de Concert"},
		{TypeName: "Nivell", Text: `Has assolit el nivell "Mestre/a". Enhorabona!`},
	} {
		if got := Localize("ca", n).Text; got != n.Text {
			t.Errorf("Localize(ca) = %q, want the stored text %q", got, n.Text)
		}
	}
}

func TestLocalizeKeepsTheStoredTextWithoutTheNeededFields(t *testing.T) {
	event := pgtype.Int4{Int32: 7, Valid: true}
	tests := []struct {
		name string
		n    Notification
	}{
		{"moderation notice has free text", Notification{TypeName: AdminTypeName, Event: event, EventTitle: "Concert", Text: "[en] Your event was withdrawn. Reason: spam"}},
		{"reminder of a deleted event", Notification{TypeName: "Recordatori", Event: event, Text: "Concert comença aviat. No hi faltis!"}},
		{"friend notice without username", Notification{TypeName: "Social", Text: "anna ha acceptat la teva sol·licitud d'amistat"}},
		{"friend signup without event title", Notification{TypeName: "Social", Event: event, FriendUsername: "anna", Text: "anna s'ha apuntat a Concert"}},
		{"level up without a quoted name", Notification{TypeName: "Nivell", Text: "Has pujat de nivell"}},
		{"unknown type", Notification{TypeName: "Altres", Text: "Text lliure"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Localize("en", tt.n).Text; got != tt.n.Text {
				t.Errorf("Localize(en) = %q, want the stored text %q", got, tt.n.Text)
			}
		})
	}
}

// The action already derived from the stored text wins, so a localized text never changes it.
func TestLocalizeUsesTheDerivedAction(t *testing.T) {
	n := Notification{
		TypeName:   "Cancelacio",
		Action:     ActionEventWithdrawn,
		Event:      pgtype.Int4{Int32: 7, Valid: true},
		EventTitle: "Taller",
		Text:       "Taller s'ha retirat.",
	}
	got := Localize("en", n)
	if got.Text != "Taller has been withdrawn." || got.Action != ActionEventWithdrawn {
		t.Errorf("Localize(en) = %+v", got)
	}
}
