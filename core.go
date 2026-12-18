package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 20920

type Track struct {
	Title          string `json:"title"`
	AIShare        float64 `json:"aiShare"`
	HumanEdits     int    `json:"humanEdits"`
	SamplesCleared bool   `json:"samplesCleared"`
	LiveMinutes    float64 `json:"liveMinutes"`
}
type Project struct {
	Tracks []Track `json:"tracks"`
}
type Item struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Detail string  `json:"detail"`
}
type Result struct {
	Score   float64            `json:"score"`
	Items   []Item             `json:"items"`
	Flags   []string           `json:"flags"`
	Summary map[string]float64 `json:"summary"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round1(v float64) float64        { return math.Round(v*10) / 10 }

// Originality: AI share dilutes it, human editing restores it (capped).
func originality(t Track) float64 {
	return clamp(100-t.AIShare*0.6+math.Min(float64(t.HumanEdits), 20)*0.5, 0, 100)
}

// RightsRisk: an uncleared sample dominates; AI share adds disclosure risk.
func rightsRisk(t Track) float64 {
	base := 10.0
	if !t.SamplesCleared {
		base = 70
	}
	return clamp(base+t.AIShare*0.2, 0, 100)
}

// Readiness: rehearsed live minutes, plus cleared material can be played.
func readiness(t Track) float64 {
	bonus := 0.0
	if t.SamplesCleared {
		bonus = 20
	}
	return clamp(t.LiveMinutes*2+bonus, 0, 100)
}

func trackScore(t Track) float64 {
	return 0.45*originality(t) + 0.35*(100-rightsRisk(t)) + 0.20*readiness(t)
}

func validate(p Project) error {
	if len(p.Tracks) == 0 {
		return fmt.Errorf("tracks must not be empty")
	}
	for i, t := range p.Tracks {
		if strings.TrimSpace(t.Title) == "" {
			return fmt.Errorf("tracks[%d].title is required", i)
		}
		if t.AIShare < 0 || t.AIShare > 100 {
			return fmt.Errorf("tracks[%d].aiShare must be 0-100", i)
		}
		if t.HumanEdits < 0 || t.LiveMinutes < 0 {
			return fmt.Errorf("tracks[%d] edits/minutes must be >= 0", i)
		}
	}
	return nil
}

func analyze(p Project) (Result, error) {
	if err := validate(p); err != nil {
		return Result{}, err
	}
	items := make([]Item, 0, len(p.Tracks))
	flags := []string{}
	var sum, riskSum, readySum float64
	for _, t := range p.Tracks {
		s := trackScore(t)
		sum += s
		riskSum += rightsRisk(t)
		readySum += readiness(t)
		items = append(items, Item{Name: t.Title, Score: round1(s),
			Detail: fmt.Sprintf("originality %.0f · rights risk %.0f · live readiness %.0f", originality(t), rightsRisk(t), readiness(t))})
		if !t.SamplesCleared {
			flags = append(flags, t.Title+": uncleared sample — clear or replace before release")
		}
		if t.AIShare >= 70 {
			flags = append(flags, t.Title+": AI share >= 70% — plan platform/society AI disclosure")
		}
		if t.LiveMinutes < 15 {
			flags = append(flags, t.Title+": under-rehearsed for live performance (<15 min)")
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	n := float64(len(p.Tracks))
	return Result{Score: round1(sum / n), Items: items, Flags: flags,
		Summary: map[string]float64{"tracks": n, "avgRightsRisk": round1(riskSum / n), "avgReadiness": round1(readySum / n)}}, nil
}

func demoProject() Project {
	return Project{Tracks: []Track{
		{Title: "Neon Requiem", AIShare: 55, HumanEdits: 18, SamplesCleared: true, LiveMinutes: 42},
		{Title: "Glass Choir", AIShare: 80, HumanEdits: 6, SamplesCleared: false, LiveMinutes: 20},
		{Title: "Paper Drums", AIShare: 25, HumanEdits: 22, SamplesCleared: true, LiveMinutes: 35},
		{Title: "Solar Etude", AIShare: 65, HumanEdits: 12, SamplesCleared: true, LiveMinutes: 12},
	}}
}
