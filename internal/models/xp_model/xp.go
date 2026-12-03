package xp_model

import (
	"sort"
	"time"
)

const (
	PointsInterestTestCompleted = 10
	PointsAttendanceConfirmed   = 20
	PointsEventRated            = 20
	PointsEventCreated          = 30
)

// Award describes XP to be written in the transaction that completes its action.
// EntityID is set for event-specific awards; a nil value uses action/date deduplication.
type Award struct {
	Action   string
	Points   int
	EntityID *int
}

type Level struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	XPRequired int    `json:"xp-required"`
}

type Summary struct {
	TotalXP            int   `json:"total-xp"`
	CurrentLevel       Level `json:"current-level"`
	NextLevelThreshold *int  `json:"next-level-threshold"`
}

type Gain struct {
	ID     int64     `json:"-"`
	Action string    `json:"action"`
	Points int       `json:"points"`
	Date   time.Time `json:"earned-at"`
}

type Page struct {
	Gains    []Gain `json:"items"`
	PageNum  int    `json:"page-num"`
	PageSize int    `json:"page-size"`
	Total    int    `json:"total"`
}

func CalculateLevel(totalXP int, levels []Level) Summary {
	ordered := append([]Level(nil), levels...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].XPRequired < ordered[j].XPRequired })
	summary := Summary{TotalXP: totalXP}
	for _, level := range ordered {
		if level.XPRequired > totalXP {
			threshold := level.XPRequired
			summary.NextLevelThreshold = &threshold
			break
		}
		summary.CurrentLevel = level
	}
	return summary
}
