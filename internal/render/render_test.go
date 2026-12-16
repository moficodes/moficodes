package render_test

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moficodes/moficodes/internal/lore"
	"github.com/moficodes/moficodes/internal/render"
	"github.com/moficodes/moficodes/internal/state"
)

func assertValidXML(t *testing.T, name, svg string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("%s invalid XML: %v\n%s", name, err, svg)
		}
	}
}

func sampleState() *state.State {
	return &state.State{
		Oracle: state.OracleState{
			Date:      "2026-12-16",
			Roll:      18,
			Title:     "Astral suspension and <Chaos> 'Test'",
			Narrative: "Forty dormant agents saved memory into snapshots via Agent Substrate and gVisor.",
			Effect:    "Sleep light and resume in < 500ms.",
		},
		Raid: state.RaidState{
			EncounterNumber: 1,
			BossID:          "oomkill-hydra",
			BossName:        "The OOMKill Hydra",
			BossTitle:       "Scourge of unbounded heaps",
			BossLore:        "Cut down one memory-leaking container and two more wake in CrashLoopBackOff.",
			CurrentHP:       84,
			MaxHP:           100,
			TotalDefeated:   0,
			LastStrike: &state.StrikeRecord{
				User:    "moficodes",
				Roll:    16,
				Damage:  16,
				Crit:    false,
				Summary: "Heavy strike for 16 damage.",
				Date:    "2026-12-16",
			},
			RecentStrikes: map[string]string{},
		},
		Ledger: []state.LedgerEntry{
			{
				User:      "moficodes",
				Roll:      20,
				FateTitle: "Mythic rollout",
				Message:   "The hearth is lit and the astrolabe is aligned. Welcome, traveler.",
				Date:      "2026-12-16",
			},
		},
	}
}

func TestWriteAllSVGsAndValidXML(t *testing.T) {
	dir := t.TempDir()
	s := sampleState()
	if err := render.WriteAllSVGs(dir, s); err != nil {
		t.Fatalf("WriteAllSVGs failed: %v", err)
	}

	expected := []string{
		"banner-dark.svg", "banner-light.svg",
		"divider-dark.svg", "divider-light.svg",
		"oracle-dark.svg", "oracle-light.svg",
		"boss-dark.svg", "boss-light.svg",
		"btn-ledger-dark.svg", "btn-ledger-light.svg",
		"btn-strike-dark.svg", "btn-strike-light.svg",
	}
	for _, f := range expected {
		raw, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatalf("missing %s: %v", f, err)
		}
		if len(raw) < 200 {
			t.Fatalf("%s unexpectedly small: %d bytes", f, len(raw))
		}
		assertValidXML(t, f, string(raw))
	}

	// Edge cases: Nat 1, Nat 20, and 0 HP boss bar.
	for _, roll := range []int{1, 20} {
		state.ApplyOracleRoll(s, roll, time.Now())
		assertValidXML(t, "oracle-edge-dark", render.RenderOracle(render.ThemeDark, s.Oracle))
		assertValidXML(t, "oracle-edge-light", render.RenderOracle(render.ThemeLight, s.Oracle))
	}
	s.Raid.CurrentHP = 0
	assertValidXML(t, "boss-zero-hp", render.RenderBoss(render.ThemeDark, s.Raid))
}

func TestOracleTableComplete(t *testing.T) {
	if len(lore.OracleTable) != 20 {
		t.Fatalf("expected 20 oracle entries, got %d", len(lore.OracleTable))
	}
	s := sampleState()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	for roll := 1; roll <= 20; roll++ {
		state.ApplyOracleRoll(s, roll, now)
		if s.Oracle.Roll != roll || s.Oracle.Title == "" || s.Oracle.Date != "2026-12-16" {
			t.Fatalf("bad oracle roll %d: %+v", roll, s.Oracle)
		}
	}
}

func TestLedgerSanitizationAndCap(t *testing.T) {
	s := sampleState()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	body := "### Tavern Note\n\nHello | <script>alert(1)</script> [click](https://evil.test)\nsecond line `code`"
	note := state.ParseIssueNote(body)
	entry, reply, err := state.ApplyLedgerSign(s, "traveler-1", note, 17, now)
	if err != nil {
		t.Fatalf("ApplyLedgerSign error: %v", err)
	}
	if strings.ContainsAny(entry.Message, "|<>`[]\n") {
		t.Fatalf("unsanitized characters leaked: %q", entry.Message)
	}
	if !strings.Contains(reply, "@traveler-1") {
		t.Fatalf("reply missing username: %s", reply)
	}

	if _, _, err := state.ApplyLedgerSign(s, "bad user!", "hi", 10, now); err == nil {
		t.Fatal("expected error for invalid username")
	}

	for i := 0; i < 12; i++ {
		_, _, err := state.ApplyLedgerSign(s, "wanderer", "hail", 12, now)
		if err != nil {
			t.Fatalf("sign %d failed: %v", i, err)
		}
	}
	if len(s.Ledger) != state.MaxLedgerEntries {
		t.Fatalf("expected ledger capped at %d, got %d", state.MaxLedgerEntries, len(s.Ledger))
	}
}

func TestBossStrikeCritDefeatAndCooldown(t *testing.T) {
	s := sampleState()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	// Cooldown test for regular user
	reply, changed, err := state.ApplyBossStrike(s, "hero-one", "For the cluster!", 15, now, true)
	if err != nil || !changed {
		t.Fatalf("first strike failed: changed=%v err=%v", changed, err)
	}
	if s.Raid.CurrentHP != 69 {
		t.Fatalf("expected 69 HP after 15 dmg from 84, got %d", s.Raid.CurrentHP)
	}
	if !strings.Contains(reply, "69 / 100 HP") {
		t.Fatalf("unexpected reply: %s", reply)
	}

	// Second strike 1 minute later should be blocked by cooldown
	_, changed, err = state.ApplyBossStrike(s, "hero-one", "Again!", 15, now.Add(time.Minute), true)
	if err != nil || changed {
		t.Fatalf("expected cooldown block, got changed=%v err=%v", changed, err)
	}

	// Nat 1 grazes for 1 dmg; Nat 20 crits for 30 dmg
	_, changed, err = state.ApplyBossStrike(s, "hero-two", "", 1, now, true)
	if err != nil || !changed || s.Raid.CurrentHP != 68 {
		t.Fatalf("expected 68 HP after Nat 1 graze, got %d (changed=%v err=%v)", s.Raid.CurrentHP, changed, err)
	}

	_, changed, err = state.ApplyBossStrike(s, "hero-three", "", 20, now, true)
	if err != nil || !changed || s.Raid.CurrentHP != 38 {
		t.Fatalf("expected 38 HP after Nat 20 crit (30 dmg), got %d", s.Raid.CurrentHP)
	}

	// Owner bypasses cooldown and finishes boss (38 HP -> two hits of 20 = 30 dmg, then 20 = 30 dmg)
	_, _, _ = state.ApplyBossStrike(s, "moficodes", "", 10, now.Add(10*time.Second), true)
	if s.Raid.CurrentHP != 28 {
		t.Fatalf("expected 28 HP, got %d", s.Raid.CurrentHP)
	}
	killReply, changed, err := state.ApplyBossStrike(s, "moficodes", "Banished!", 20, now.Add(20*time.Second), true)
	if err != nil || !changed {
		t.Fatalf("killing blow failed: %v", err)
	}
	if s.Raid.TotalDefeated != 1 || s.Raid.EncounterNumber != 2 || s.Raid.BossID != "cascading-timeout-lich" {
		t.Fatalf("boss did not rotate cleanly: %+v", s.Raid)
	}
	if s.Raid.CurrentHP != 120 || s.Raid.MaxHP != 120 {
		t.Fatalf("next boss HP not reset: %d/%d", s.Raid.CurrentHP, s.Raid.MaxHP)
	}
	if len(s.Raid.Slayers) != 1 || s.Raid.Slayers[0].User != "moficodes" {
		t.Fatalf("slayer not recorded: %+v", s.Raid.Slayers)
	}
	if !strings.Contains(killReply, "vanquished") {
		t.Fatalf("expected vanquished celebration, got: %s", killReply)
	}
}

func TestUpdateREADMEIdempotent(t *testing.T) {
	dir := t.TempDir()
	readme := filepath.Join(dir, "README.md")
	initial := "# Title\n\n<!-- SLAYERS:START -->\nold\n<!-- SLAYERS:END -->\n\n<!-- LEDGER:START -->\nold\n<!-- LEDGER:END -->\n"
	if err := os.WriteFile(readme, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	s := sampleState()
	if err := render.UpdateREADME(readme, s); err != nil {
		t.Fatalf("UpdateREADME first pass: %v", err)
	}
	first, _ := os.ReadFile(readme)
	if !strings.Contains(string(first), "@moficodes") {
		t.Fatalf("expected @moficodes in ledger: %s", first)
	}

	if err := render.UpdateREADME(readme, s); err != nil {
		t.Fatalf("UpdateREADME second pass: %v", err)
	}
	second, _ := os.ReadFile(readme)
	if string(first) != string(second) {
		t.Fatalf("UpdateREADME not idempotent:\n%s\n---\n%s", first, second)
	}
}

func TestNoEmOrEnDashesInGeneratedOutput(t *testing.T) {
	dir := t.TempDir()
	s := sampleState()
	if err := render.WriteAllSVGs(dir, s); err != nil {
		t.Fatalf("WriteAllSVGs failed: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if strings.ContainsAny(text, "\u2014\u2013") {
			t.Fatalf("%s contains em or en dash", e.Name())
		}
	}
}
