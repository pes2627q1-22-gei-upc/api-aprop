package sqlc

import (
	"strings"
	"testing"
)

// TestListMapEvents_EndDateOrDoesNotBypassFilters guards the WHERE precedence of
// ListMapEvents. AND binds tighter than OR, so an unparenthesized
// "AND e.enddate IS NULL OR e.enddate > now()" lets any event with a future
// end date skip the bounding box, the non-null coordinates and the active-state
// filters.
func TestListMapEvents_EndDateOrDoesNotBypassFilters(t *testing.T) {
	lower := strings.ToLower(listMapEvents)

	fromIdx := strings.LastIndex(lower, "from events")
	if fromIdx < 0 {
		t.Fatal("FROM Events not found in ListMapEvents SQL")
	}
	whereRel := strings.Index(lower[fromIdx:], "where ")
	if whereRel < 0 {
		t.Fatal("main WHERE clause not found in ListMapEvents SQL")
	}
	where := lower[fromIdx+whereRel:]
	if orderIdx := strings.Index(where, "order by"); orderIdx >= 0 {
		where = where[:orderIdx]
	}

	required := []string{
		"(ue.id is null or ue.state='active'::unofficialeventstate)",
		"e.latitude is not null",
		"e.longitude is not null",
		"not (e.latitude = 0 and e.longitude = 0)",
		"e.latitude >=",
		"e.latitude <=",
		"e.longitude >=",
		"e.longitude <=",
		"(e.enddate is null or e.enddate > now())",
	}
	for _, frag := range required {
		if !strings.Contains(where, frag) {
			t.Errorf("ListMapEvents WHERE missing %q\n%s", frag, where)
		}
	}

	if ors := topLevelOrSpans(where); len(ors) > 0 {
		t.Fatalf("ListMapEvents WHERE has a top-level OR, so earlier AND filters can be bypassed: %q\n%s", ors, where)
	}
}

// topLevelOrSpans returns each " or " that sits outside parentheses and quotes.
func topLevelOrSpans(sql string) []string {
	var found []string
	depth := 0
	for i := 0; i < len(sql); i++ {
		switch sql[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case '\'':
			i++
			for i < len(sql) && sql[i] != '\'' {
				i++
			}
		default:
			if depth == 0 && strings.HasPrefix(sql[i:], " or ") {
				found = append(found, " or ")
				i += len(" or ") - 1
			}
		}
	}
	return found
}
