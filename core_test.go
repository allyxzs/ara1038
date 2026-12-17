package main

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDemoModerate(t *testing.T) {
	r, err := Assess(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.OverallScore <= 0 || r.OverallScore >= 75 || len(r.Actions) == 0 {
		t.Fatalf("unexpected demo result: %+v", r)
	}
}
func TestUngroundedIsCriticalGrounding(t *testing.T) {
	in := demoInput()
	in.Grounded = "no"
	r, _ := Assess(in)
	if r.GroundingLevel != "critical" {
		t.Fatalf("grounding level = %s", r.GroundingLevel)
	}
	found := false
	for _, a := range r.Actions {
		if a == "fix_grounding" {
			found = true
		}
	}
	if !found {
		t.Fatalf("actions missing fix_grounding: %v", r.Actions)
	}
}
func TestHealthySystemLowRisk(t *testing.T) {
	r, _ := Assess(AssessInput{ShadePct: 0, DaysSinceCleaning: 10, InverterAgeYears: 1, StormsPerYear: 1, Grounded: "yes"})
	if r.OverallLevel != "low" || r.Actions[0] != "keep_monitoring" {
		t.Fatalf("unexpected: %+v", r)
	}
}
func TestValidation(t *testing.T) {
	if _, err := Assess(AssessInput{ShadePct: 200, Grounded: "yes"}); err == nil {
		t.Fatal("expected shade error")
	}
	if _, err := Assess(AssessInput{Grounded: "maybe"}); err == nil {
		t.Fatal("expected grounded error")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("grafico not deterministic svg")
	}
}
func dictKeys(t *testing.T, lang, next string) []string {
	t.Helper()
	start := strings.Index(pageHTML, `"`+lang+`": {`)
	if start < 0 {
		t.Fatalf("dict %s missing", lang)
	}
	rest := pageHTML[start+len(lang)+5:]
	end := len(rest)
	if next != "" {
		end = strings.Index(rest, `}, "`+next+`": {`)
	} else {
		end = strings.Index(rest, "}};")
	}
	block := rest[:end]
	keys := []string{}
	for _, m := range regexp.MustCompile(`"([a-z0-9_]+)":`).FindAllStringSubmatch(block, -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}
func TestTrilingualPage(t *testing.T) {
	en, pt, es := dictKeys(t, "en", "pt"), dictKeys(t, "pt", "es"), dictKeys(t, "es", "")
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(pt, ",") != strings.Join(es, ",") {
		t.Fatalf("i18n keys differ: %d %d %d", len(en), len(pt), len(es))
	}
	if len(en) < 25 {
		t.Fatalf("too few keys: %d", len(en))
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1038-lang", `||"en"`} {
		if !strings.Contains(pageHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}
func TestReadmesLinkEachOther(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"README.pt-BR.md", "README.es.md", "demo.gif"} {
		if !strings.Contains(string(en), s) {
			t.Fatalf("README.md missing %s", s)
		}
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.md") {
			t.Fatalf("%s missing or not linking back", f)
		}
	}
}
