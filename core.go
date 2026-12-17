package main

import (
	"fmt"
	"math"
)

type AssessInput struct {
	ShadePct         float64 `json:"shade_pct"`
	DaysSinceCleaning float64 `json:"days_since_cleaning"`
	InverterAgeYears float64 `json:"inverter_age_years"`
	StormsPerYear    float64 `json:"storms_per_year"`
	Grounded         string  `json:"grounded"`
}

type AssessResult struct {
	OverallScore     float64  `json:"overall_score"`
	OverallLevel     string   `json:"overall_level"`
	ShadeLevel       string   `json:"shade_level"`
	SoilingLevel     string   `json:"soiling_level"`
	InverterLevel    string   `json:"inverter_level"`
	StormLevel       string   `json:"storm_level"`
	GroundingLevel   string   `json:"grounding_level"`
	EstimatedLossPct float64  `json:"estimated_loss_pct"`
	Actions          []string `json:"actions"`
}

func level(score float64) string {
	switch {
	case score < 25:
		return "low"
	case score < 50:
		return "moderate"
	case score < 75:
		return "high"
	default:
		return "critical"
	}
}
func cap100(v float64) float64 { return math.Min(100, math.Max(0, v)) }
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func Assess(in AssessInput) (AssessResult, error) {
	if in.ShadePct < 0 || in.ShadePct > 100 {
		return AssessResult{}, fmt.Errorf("shade_pct must be between 0 and 100")
	}
	if in.DaysSinceCleaning < 0 || in.DaysSinceCleaning > 3650 {
		return AssessResult{}, fmt.Errorf("days_since_cleaning must be between 0 and 3650")
	}
	if in.InverterAgeYears < 0 || in.InverterAgeYears > 40 {
		return AssessResult{}, fmt.Errorf("inverter_age_years must be between 0 and 40")
	}
	if in.StormsPerYear < 0 || in.StormsPerYear > 100 {
		return AssessResult{}, fmt.Errorf("storms_per_year must be between 0 and 100")
	}
	if in.Grounded != "yes" && in.Grounded != "no" {
		return AssessResult{}, fmt.Errorf("grounded must be yes or no")
	}
	shade := cap100(in.ShadePct * 4)
	soiling := cap100(in.DaysSinceCleaning / 3)
	inverter := cap100(in.InverterAgeYears * 9)
	storm := cap100(in.StormsPerYear * 10)
	grounding := 15.0
	if in.Grounded == "no" {
		grounding = 90
	}
	overall := 0.25*shade + 0.20*soiling + 0.25*inverter + 0.15*storm + 0.15*grounding
	loss := math.Min(60, in.ShadePct*0.7+math.Min(15, in.DaysSinceCleaning*0.03)+math.Max(0, in.InverterAgeYears-8)*0.5)
	actions := []string{}
	if shade >= 50 {
		actions = append(actions, "trim_shade")
	}
	if soiling >= 50 {
		actions = append(actions, "clean_panels")
	}
	if inverter >= 50 {
		actions = append(actions, "plan_inverter_service")
	}
	if storm >= 50 {
		actions = append(actions, "check_mounting_and_spd")
	}
	if in.Grounded == "no" {
		actions = append(actions, "fix_grounding")
	}
	if len(actions) == 0 {
		actions = append(actions, "keep_monitoring")
	}
	return AssessResult{
		OverallScore: round1(overall), OverallLevel: level(overall),
		ShadeLevel: level(shade), SoilingLevel: level(soiling),
		InverterLevel: level(inverter), StormLevel: level(storm),
		GroundingLevel: level(grounding), EstimatedLossPct: round1(loss),
		Actions: actions,
	}, nil
}

func demoInput() AssessInput {
	return AssessInput{ShadePct: 10, DaysSinceCleaning: 90, InverterAgeYears: 4, StormsPerYear: 6, Grounded: "yes"}
}

func graficoSVG() string {
	in := demoInput()
	scores := []struct {
		label string
		score float64
	}{
		{"Shade", cap100(in.ShadePct * 4)}, {"Soiling", cap100(in.DaysSinceCleaning / 3)},
		{"Inverter", cap100(in.InverterAgeYears * 9)}, {"Storms", cap100(in.StormsPerYear * 10)},
		{"Grounding", 15},
	}
	bars := ""
	for i, s := range scores {
		h := 260 * s.score / 100
		x := 70 + i*160
		bars += fmt.Sprintf(`<rect x="%d" y="%.1f" width="96" height="%.1f" rx="10" fill="#ff5a4e"/>`, x, 330-h, h)
		bars += fmt.Sprintf(`<text x="%d" y="358" fill="#c7d2e2" font-size="17" text-anchor="middle">%s</text>`, x+48, s.label)
		bars += fmt.Sprintf(`<text x="%d" y="%.1f" fill="#fff" font-size="16" text-anchor="middle">%.0f</text>`, x+48, 318-h, s.score)
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 400"><rect width="880" height="400" fill="#0b0f16"/>` +
		`<text x="40" y="42" fill="#fff" font-size="24" font-family="sans-serif">ARA 1038 — demo risk scores (0-100)</text>` + bars + "</svg>\n"
}
