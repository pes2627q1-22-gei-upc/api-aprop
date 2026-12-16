package notification_model

import (
	"fmt"
	"regexp"
	"strings"

	"api-aprop/internal/models/language_model"
)

// phrases are the fixed texts of the notifications in one language. Each %s is filled with the structured fields of
// the notification (event title, friend username or level name), never parsed back from the stored text.
type phrases struct {
	reminder       string // event title
	ratingReminder string // event title
	recommendation string // event title
	eventCancelled string // event title
	eventWithdrawn string // event title
	friendRequest  string // username
	friendAccepted string // username
	friendRejected string // username
	friendRemoved  string // username
	friendSignup   string // username, event title
	friendUnenroll string // username, event title
	levelUp        string // level name
	schedule       string // event schedule, appended to the reminders and the recommendations
}

// TODO(DP-072): the Spanish and English texts are proposed by the backend. The Catalan ones are the texts the
// notifications are stored with (notifications.sql, moderation.sql, user_service and xp_repository).
var localizedPhrases = map[string]phrases{
	language_model.Catalan: {
		reminder:       "%s comença aviat. No hi faltis!",
		ratingReminder: "No t'oblidis de valorar l'esdeveniment %s!",
		recommendation: "%s et pot interessar, fes-li una ullada!",
		eventCancelled: "%s s'ha cancel·lat.",
		eventWithdrawn: "%s s'ha retirat.",
		friendRequest:  "%s t'ha enviat una sol·licitud d'amistat.",
		friendAccepted: "%s ha acceptat la teva sol·licitud d'amistat",
		friendRejected: "%s ha rebutjat la teva sol·licitud d'amistat",
		friendRemoved:  "%s ha eliminat la seva amistat amb tu",
		friendSignup:   "%s s'ha apuntat a %s",
		friendUnenroll: "%s s'ha desapuntat de %s",
		levelUp:        `Has assolit el nivell "%s". Enhorabona!`,
		schedule:       "Horari: %s",
	},
	language_model.Spanish: {
		reminder:       "%s empieza pronto. ¡No te lo pierdas!",
		ratingReminder: "¡No olvides valorar el evento %s!",
		recommendation: "%s te puede interesar, ¡échale un vistazo!",
		eventCancelled: "%s se ha cancelado.",
		eventWithdrawn: "%s se ha retirado.",
		friendRequest:  "%s te ha enviado una solicitud de amistad.",
		friendAccepted: "%s ha aceptado tu solicitud de amistad",
		friendRejected: "%s ha rechazado tu solicitud de amistad",
		friendRemoved:  "%s ha eliminado su amistad contigo",
		friendSignup:   "%s se ha apuntado a %s",
		friendUnenroll: "%s se ha desapuntado de %s",
		levelUp:        `Has alcanzado el nivel "%s". ¡Enhorabuena!`,
		schedule:       "Horario: %s",
	},
	language_model.English: {
		reminder:       "%s starts soon. Don't miss it!",
		ratingReminder: "Don't forget to rate the event %s!",
		recommendation: "%s might interest you, take a look!",
		eventCancelled: "%s has been cancelled.",
		eventWithdrawn: "%s has been withdrawn.",
		friendRequest:  "%s sent you a friend request.",
		friendAccepted: "%s accepted your friend request",
		friendRejected: "%s declined your friend request",
		friendRemoved:  "%s removed you as a friend",
		friendSignup:   "%s signed up for %s",
		friendUnenroll: "%s is no longer signed up for %s",
		levelUp:        `You reached the "%s" level. Congratulations!`,
		schedule:       "Schedule: %s",
	},
}

// levelName finds the quoted level name of a Nivell text (xp_repository); the app reads it the same way.
var levelName = regexp.MustCompile(`"([^"]+)"`)

// Localize returns n with its text written in lang from the action and the structured fields: the event title and
// schedule (already translated by the caller), the friend username or the level name. The reminders and the
// recommendations also say the schedule of the event. A notification without a fixed text (the moderation notices,
// whose reason is free text) or without the fields its text needs keeps the stored text. An unsupported lang is
// treated as the default language.
func Localize(lang string, n Notification) Notification {
	p, ok := localizedPhrases[lang]
	if !ok {
		p = localizedPhrases[language_model.Default]
	}
	action := n.Action
	if action == "" {
		action = DeriveAction(n)
	}
	if text, ok := localizedText(p, action, n); ok {
		n.Text = text
	}
	return n
}

func localizedText(p phrases, action string, n Notification) (string, bool) {
	title := oneLine(n.EventTitle)
	user := strings.TrimSpace(n.FriendUsername)

	withTitle := func(format string) (string, bool) {
		if title == "" {
			return "", false
		}
		return fmt.Sprintf(format, title), true
	}
	withSchedule := func(format string) (string, bool) {
		text, ok := withTitle(format)
		if !ok {
			return "", false
		}
		if schedule := oneLine(n.EventSchedule); schedule != "" {
			text += " " + fmt.Sprintf(p.schedule, schedule)
		}
		return text, true
	}
	withUser := func(format string) (string, bool) {
		if user == "" {
			return "", false
		}
		return fmt.Sprintf(format, user), true
	}
	withUserAndTitle := func(format string) (string, bool) {
		if user == "" || title == "" {
			return "", false
		}
		return fmt.Sprintf(format, user, title), true
	}

	switch action {
	case ActionReminder:
		return withSchedule(p.reminder)
	case ActionRecommendation:
		return withSchedule(p.recommendation)
	case ActionRatingReminder:
		return withTitle(p.ratingReminder)
	case ActionEventCancelled:
		return withTitle(p.eventCancelled)
	case ActionEventWithdrawn:
		return withTitle(p.eventWithdrawn)
	case ActionFriendRequest:
		return withUser(p.friendRequest)
	case ActionFriendAccepted:
		return withUser(p.friendAccepted)
	case ActionFriendRejected:
		return withUser(p.friendRejected)
	case ActionFriendRemoved:
		return withUser(p.friendRemoved)
	case ActionFriendSignup:
		return withUserAndTitle(p.friendSignup)
	case ActionFriendUnenroll:
		return withUserAndTitle(p.friendUnenroll)
	case ActionLevelUp:
		m := levelName.FindStringSubmatch(n.Text)
		if m == nil {
			return "", false
		}
		return fmt.Sprintf(p.levelUp, m[1]), true
	default:
		return "", false
	}
}

// oneLine joins the lines and spaces of a text (a Gencat schedule can span several lines) into a single line.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
