package catalog

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// The rules lich holds a template to (internal/bots/catalog.go), and one more:
// a field lich would ignore is refused here.
func TestCatalog(t *testing.T) {
	raw, err := os.ReadFile("catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var cat struct {
		FormatVersion int `json:"formatVersion"`
		Bots          []struct {
			ID, Name, Role, Category, Line, Look, Instructions string
			Routines                                           []struct {
				Name, Prompt, Event, Clock string
				Every                      int
				Days                       []int
				Filter                     struct {
					Base, Label             string
					Drafts, Writers, Failed bool
				}
			}
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&cat); err != nil {
		t.Fatal(err)
	}
	if cat.FormatVersion != 1 || len(raw) > 1<<20 {
		t.Fatalf("format %d, %d bytes", cat.FormatVersion, len(raw))
	}
	looks := []string{"king", "smith", "mage", "scout", "rogue", "cleric", "bard", "druid"}
	events := []string{"pr_opened", "review_requested", "checks_failed", "pr_comment", "my_pr_reviewed",
		"pr_merged", "issue_opened", "run_finished"}
	clock := regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	hidden := func(s string) bool {
		return strings.ContainsFunc(s, func(r rune) bool {
			return r != '\n' && r != '\t' && (unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Variation_Selector))
		})
	}
	line := func(s string, limit int) bool {
		return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= limit && !strings.ContainsAny(s, "\n\t") && !hidden(s)
	}
	text := func(s string) bool { return strings.TrimSpace(s) != "" && len(s) <= 8192 && !hidden(s) }
	seen := map[string]bool{}
	for _, b := range cat.Bots {
		ok := line(b.ID, 60) && !seen[b.ID] && line(b.Name, 60) && line(b.Role, 40) && line(b.Category, 40) &&
			line(b.Line, 120) && slices.Contains(looks, b.Look) && text(b.Instructions) && len(b.Routines) <= 8
		seen[b.ID] = true
		if !ok {
			t.Errorf("%q does not hold", b.ID)
		}
		for _, r := range b.Routines {
			ok := line(r.Name, 60) && text(r.Prompt) && !hidden(r.Filter.Base+r.Filter.Label) &&
				len(r.Filter.Base) <= 100 && len(r.Filter.Label) <= 100
			switch {
			case r.Event != "":
				ok = ok && slices.Contains(events, r.Event) && r.Clock == "" && r.Every >= 0 && r.Every <= 7*24*60
			case r.Clock != "":
				ok = ok && clock.MatchString(r.Clock) && r.Every == 0
			default:
				ok = ok && r.Every >= 5 && r.Every <= 7*24*60
			}
			for _, day := range r.Days {
				ok = ok && day >= 0 && day <= 6
			}
			if !ok {
				t.Errorf("%q: routine %q does not hold", b.ID, r.Name)
			}
		}
	}
}
