package main

import (
	"fmt"
	"sort"
)

// Record is preservation metadata for one archived item. Demo records are
// fictional and labelled; language labels are placeholders, never real
// peoples, languages or vocabulary.
type Record struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	LanguageLabel string `json:"language_label"`
	MediaType     string `json:"media_type"`
	DurationSec   int    `json:"duration_sec"`
	Consent       string `json:"consent"`      // granted | pending | unknown
	AccessLevel   string `json:"access_level"` // public | community | restricted
	Checksum      bool   `json:"checksum"`
	BackupCopies  int    `json:"backup_copies"`
	RecordedYear  int    `json:"recorded_year"`
}

type Item struct {
	Title string `json:"title"`
	Meta  string `json:"meta"`
	Badge string `json:"badge"`
	Score int    `json:"score"`
	Flags []string `json:"flags"`
}

type Summary struct {
	Agent     string           `json:"agent"`
	Fictional bool             `json:"fictional"`
	Metrics   map[string]any   `json:"metrics"`
	Items     []Item           `json:"items"`
	Warnings  []string         `json:"warnings"`
	ByAccess  map[string]int   `json:"by_access"`
}

// Score: checksum 25, copies (>=3:25, 2:15, 1:5, 0:0), granted consent 25,
// complete metadata (title+language label+year) 25.
func Score(r Record) (int, []string) {
	score := 0
	var flags []string
	if r.Checksum {
		score += 25
	} else {
		flags = append(flags, "missing_checksum")
	}
	switch {
	case r.BackupCopies >= 3:
		score += 25
	case r.BackupCopies == 2:
		score += 15
	case r.BackupCopies == 1:
		score += 5
		flags = append(flags, "single_copy")
	default:
		flags = append(flags, "single_copy")
	}
	if r.Consent == "granted" {
		score += 25
	} else {
		flags = append(flags, "consent_not_granted")
	}
	if r.Title != "" && r.LanguageLabel != "" && r.RecordedYear > 0 {
		score += 25
	}
	if r.AccessLevel == "restricted" {
		flags = append(flags, "restricted_access")
	}
	return score, flags
}

func DemoRecords() []Record {
	return []Record{
		{"r1", "River story recording (fictional example)", "Example Language A (fictional)", "audio", 1800, "granted", "community", true, 3, 2024},
		{"r2", "Seasonal calendar notes (fictional example)", "Example Language B (fictional)", "text", 0, "granted", "public", true, 2, 2023},
		{"r3", "Celebration songs session (fictional example)", "Example Language C (fictional)", "audio", 2700, "pending", "restricted", false, 1, 2025},
		{"r4", "Trail place-names walk (fictional example)", "Example Language A (fictional)", "video", 1200, "granted", "community", false, 2, 0},
		{"r5", "Seed-keeping interview (fictional example)", "Example Language B (fictional)", "audio", 1500, "unknown", "restricted", true, 1, 2022},
	}
}

func Audit(records []Record) (Summary, error) {
	if len(records) == 0 {
		return Summary{}, fmt.Errorf("no records provided")
	}
	seen := map[string]bool{}
	warnSet := map[string]bool{"fictional_data": true}
	byAccess := map[string]int{}
	totalSec, totalScore, atRisk := 0, 0, 0
	items := []Item{}
	for _, r := range records {
		if r.ID == "" || seen[r.ID] {
			return Summary{}, fmt.Errorf("record ids must be present and unique")
		}
		seen[r.ID] = true
		if r.DurationSec < 0 || r.BackupCopies < 0 {
			return Summary{}, fmt.Errorf("record %s has negative duration/copies", r.ID)
		}
		score, flags := Score(r)
		for _, f := range flags {
			warnSet[f] = true
		}
		byAccess[r.AccessLevel]++
		totalSec += r.DurationSec
		totalScore += score
		if score < 60 {
			atRisk++
		}
		if flags == nil {
			flags = []string{}
		}
		items = append(items, Item{
			Title: r.Title,
			Meta:  fmt.Sprintf("%s · %s · %s · consent %s · %d copies", r.LanguageLabel, r.MediaType, r.AccessLevel, r.Consent, r.BackupCopies),
			Badge: fmt.Sprintf("%d/100", score), Score: score, Flags: flags,
		})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Score < items[j].Score })
	warnings := []string{}
	for _, code := range []string{"fictional_data", "single_copy", "missing_checksum", "consent_not_granted", "restricted_access"} {
		if warnSet[code] {
			warnings = append(warnings, code)
		}
	}
	mean := float64(totalScore) / float64(len(records))
	return Summary{
		Agent: "ara1372", Fictional: true,
		Metrics: map[string]any{
			"records": len(records), "mean_score": mean,
			"total_minutes": totalSec / 60, "at_risk": atRisk,
		},
		Items: items, Warnings: warnings, ByAccess: byAccess,
	}, nil
}
