package event_model

// Limits of an unofficial event, taken from the Flutter create/edit form
// (frontend-aprop lib/features/activities/presentation/view_models/create_activity_view_model.dart
// and create_activity_screen.dart). Lengths are Unicode code points, so an
// accented Catalan letter counts as one character, as it does on the client.
const (
	// MaxTitleRunes is maxActivityTitleLength. The title is required.
	MaxTitleRunes = 80
	// MaxDescriptionRunes is maxActivityDescriptionLength. The description is required.
	MaxDescriptionRunes = 1000
	// MaxAddressRunes is maxActivityDirectionsLength. The form stores the directions in address.
	MaxAddressRunes = 200
	// MaxPlaceRunes uses the same directions limit: the client shows place together with address
	// in that field (activity_json_mapper.dart).
	MaxPlaceRunes = MaxAddressRunes
	// MaxScheduleNoteRunes is maxActivityScheduleNoteLength, the free-text note only.
	MaxScheduleNoteRunes = 120
	// MaxCategories is maxActivityCategories.
	MaxCategories = 3
)

const (
	// Longest clock the form writes: "23.00 h – 23.00 h" (Catalan or Spanish, two-digit hours).
	maxScheduleClockRunes = 17
	// The note is joined with " · ".
	maxScheduleSeparatorRunes = 3
)

// MaxScheduleRunes is the longest schedule the form can submit: the clock, the
// separator and a note of MaxScheduleNoteRunes.
const MaxScheduleRunes = maxScheduleClockRunes + maxScheduleSeparatorRunes + MaxScheduleNoteRunes
