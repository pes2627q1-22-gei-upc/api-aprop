package sqlc

import (
	"strings"
	"testing"
)

// TestGetPopularEvents_DeterministicPaginationAndDedup guards against Taiga #362:
// GetPopularEvents must include an id ASC tiebreaker inside the paged CTE before
// LIMIT/OFFSET, deduplicate official events by code, and support exclude_ids.
func TestGetPopularEvents_DeterministicPaginationAndDedup(t *testing.T) {
	lower := strings.ToLower(getPopularEvents)
	required := []string{
		"partition by code, case when code is not null and code > 0 then 0 else id end",
		"order by num_signups desc, enddate asc nulls last, id asc\n    limit $1 offset $2",
		"order by p.num_signups desc, p.enddate asc nulls last, p.id asc",
		"cardinality($3::int[]) = 0",
		"not (e.id = any($3::int[]))",
		"oe_ex.code = oe.code and oe_ex.id = any($3::int[])",
	}
	for _, frag := range required {
		if !strings.Contains(lower, frag) {
			t.Errorf("GetPopularEvents SQL missing %q\n%s", frag, getPopularEvents)
		}
	}
}

func TestListRecommendedAndSearch_DedupByOfficialCode(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		fragments []string
	}{
		{
			name:  "ListEvents",
			query: listEvents,
			fragments: []string{
				"partition by oe.code, case when oe.code is not null and oe.code > 0 then 0 else e.id end",
				"where rn = 1",
				"order by enddate asc nulls last, id asc\n    limit $1 offset $2",
				"order by p.enddate asc nulls last, p.id asc",
			},
		},
		{
			name:  "ListRecommendedEvents",
			query: listRecommendedEvents,
			fragments: []string{
				"partition by se.code, case when se.code is not null and se.code > 0 then 0 else se.id end",
				"where rn = 1",
				"order by score desc, num_signups desc, enddate asc nulls last, id asc",
				"order by pe.score desc, pe.num_signups desc, pe.enddate asc nulls last, pe.id asc",
			},
		},
		{
			name:  "SearchEventsWithRelevance",
			query: searchEventsWithRelevance,
			fragments: []string{
				"partition by code, case when code is not null and code > 0 then 0 else id end",
				"where rn = 1",
				"order by relevance desc, startdate asc nulls last, id asc\n    limit $1 offset $2",
				"order by p.relevance desc, p.startdate asc nulls last, p.id asc",
			},
		},
		{
			name:  "CountSearchEvents",
			query: countSearchEvents,
			fragments: []string{
				"count(distinct",
				"when oe.code is not null and oe.code > 0 then 'code:' || oe.code::text else 'id:' || e.id::text",
			},
		},
		{
			name:  "FindOfficialEventByCodeAndLocation",
			query: findOfficialEventByCodeAndLocation,
			fragments: []string{
				"join officialevents oe on oe.id = e.id",
				"oe.code = $1::bigint",
				"coalesce(e.place, '') = coalesce($2::text, '')",
				"coalesce(e.municipality, '') = coalesce($3::text, '')",
				"order by e.id asc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lower := strings.ToLower(tt.query)
			for _, frag := range tt.fragments {
				if !strings.Contains(lower, frag) {
					t.Errorf("%s SQL missing %q\n%s", tt.name, frag, tt.query)
				}
			}
		})
	}
}
