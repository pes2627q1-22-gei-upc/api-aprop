package xp_model

import (
	"errors"
	"sort"
	"strings"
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

// Validate enforces the rules every XP award must meet before it is persisted.
func (a Award) Validate() error {
	if strings.TrimSpace(a.Action) == "" {
		return errors.New("award XP: action must not be empty")
	}
	if a.Points <= 0 {
		return errors.New("award XP: points must be positive")
	}
	return nil
}

type Level struct {
	ID         int    `json:"id"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	XPRequired int    `json:"xp-required"`
}

// Badge is one of the five level badges on a profile (Tasca #213).
type Badge struct {
	Level              int    `json:"level"`
	Name               string `json:"name"`
	RequiredExperience int    `json:"required-experience"`
	Unlocked           bool   `json:"unlocked"`
}

type Summary struct {
	TotalXP            int     `json:"total-xp"`
	CurrentLevel       Level   `json:"current-level"`
	NextLevelThreshold *int    `json:"next-level-threshold"`
	Badges             []Badge `json:"badges"`
}

// ProvisionalLevels is the seeded catalog (Curiós/a … Ambaixador/a cultural).
// DP-051 (resolta): names and thresholds confirmed on 2026-12-03.
func ProvisionalLevels() []Level {
	return []Level{
		{ID: 1, Number: 1, Name: "Curiós/a", XPRequired: 0},
		{ID: 2, Number: 2, Name: "Explorador/a", XPRequired: 100},
		{ID: 3, Number: 3, Name: "Aventurer/a cultural", XPRequired: 340},
		{ID: 4, Number: 4, Name: "Descobridor/a cultural", XPRequired: 500},
		{ID: 5, Number: 5, Name: "Ambaixador/a cultural", XPRequired: 1000},
	}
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
	if len(levels) == 0 {
		// No rows in levels yet: still expose level 1 and the five badges.
		levels = ProvisionalLevels()
	}
	ordered := append([]Level(nil), levels...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].XPRequired == ordered[j].XPRequired {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].XPRequired < ordered[j].XPRequired
	})
	summary := Summary{TotalXP: totalXP, Badges: make([]Badge, 0, len(ordered))}
	foundCurrent := false
	for i, level := range ordered {
		level.Number = i + 1
		ordered[i] = level
		summary.Badges = append(summary.Badges, Badge{
			Level:              level.Number,
			Name:               level.Name,
			RequiredExperience: level.XPRequired,
			Unlocked:           totalXP >= level.XPRequired,
		})
		if level.XPRequired > totalXP {
			if summary.NextLevelThreshold == nil {
				threshold := level.XPRequired
				summary.NextLevelThreshold = &threshold
			}
			continue
		}
		summary.CurrentLevel = level
		foundCurrent = true
	}
	if !foundCurrent && len(ordered) > 0 {
		summary.CurrentLevel = ordered[0]
		summary.NextLevelThreshold = nil
		if len(ordered) > 1 {
			threshold := ordered[1].XPRequired
			summary.NextLevelThreshold = &threshold
		}
	}
	return summary
}
