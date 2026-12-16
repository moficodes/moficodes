package render

import (
	"fmt"
	"os"
	"strings"

	"github.com/moficodes/moficodes/internal/state"
)

const (
	ledgerStart = "<!-- LEDGER:START -->"
	ledgerEnd   = "<!-- LEDGER:END -->"
	slayersStart = "<!-- SLAYERS:START -->"
	slayersEnd   = "<!-- SLAYERS:END -->"
)

// UpdateREADME replaces the dynamic Ledger and Slayers sections inside readmePath.
func UpdateREADME(readmePath string, s *state.State) error {
	raw, err := os.ReadFile(readmePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", readmePath, err)
	}
	content := string(raw)

	content, err = replaceMarkerBlock(content, ledgerStart, ledgerEnd, buildLedgerTable(s.Ledger))
	if err != nil {
		return err
	}
	content, err = replaceMarkerBlock(content, slayersStart, slayersEnd, buildSlayersTable(s.Raid.Slayers))
	if err != nil {
		return err
	}

	if err := os.WriteFile(readmePath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", readmePath, err)
	}
	return nil
}

func replaceMarkerBlock(doc, startMarker, endMarker, replacement string) (string, error) {
	startIdx := strings.Index(doc, startMarker)
	if startIdx == -1 {
		return "", fmt.Errorf("missing marker %q", startMarker)
	}
	afterStart := startIdx + len(startMarker)
	endIdx := strings.Index(doc[afterStart:], endMarker)
	if endIdx == -1 {
		return "", fmt.Errorf("missing marker %q", endMarker)
	}
	endAbs := afterStart + endIdx

	var out strings.Builder
	out.WriteString(doc[:afterStart])
	out.WriteByte('\n')
	out.WriteString(strings.TrimSpace(replacement))
	out.WriteByte('\n')
	out.WriteString(doc[endAbs:])
	return out.String(), nil
}

func buildLedgerTable(entries []state.LedgerEntry) string {
	if len(entries) == 0 {
		return "_No travelers have inscribed the ledger yet. Click the plaque above to roll the first d20!_"
	}
	var b strings.Builder
	b.WriteString("| Adventurer | d20 | Fate | Tavern Note | Date |\n")
	b.WriteString("| :--- | :---: | :--- | :--- | :---: |\n")
	for _, e := range entries {
		user := state.SanitizeText(e.User, 39)
		fate := state.SanitizeText(e.FateTitle, 32)
		msg := state.SanitizeText(e.Message, 72)
		date := state.SanitizeText(e.Date, 16)
		fmt.Fprintf(&b, "| [@%s](https://github.com/%s) | `%d` | %s | %s | %s |\n",
			user, user, e.Roll, fate, msg, date)
	}
	return b.String()
}

func buildSlayersTable(slayers []state.SlayerRecord) string {
	if len(slayers) == 0 {
		return "_The Hall of Slayers awaits its first Champion — strike the active beast above!_"
	}
	var b strings.Builder
	b.WriteString("| Encounter | Vanquished Beast | Champion | Killing Roll | Date |\n")
	b.WriteString("| :---: | :--- | :--- | :---: | :---: |\n")
	for _, sl := range slayers {
		user := state.SanitizeText(sl.User, 39)
		boss := state.SanitizeText(sl.BossName, 48)
		date := state.SanitizeText(sl.Date, 16)
		fmt.Fprintf(&b, "| #%d | %s | [@%s](https://github.com/%s) | `%d` (%d dmg) | %s |\n",
			sl.EncounterNumber, boss, user, user, sl.Roll, sl.Damage, date)
	}
	return b.String()
}
