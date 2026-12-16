// Package state manages persistence, sanitization, dice rolling, and mutations
// for the profile chronicle state stored in data/state.json.
package state

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/moficodes/moficodes/internal/lore"
)

const (
	MaxLedgerEntries = 8
	MaxSlayerRecords = 10
	StrikeCooldown   = 5 * time.Minute
	OwnerHandle      = "moficodes"
)

var validUsernameRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,39}$`)

// State represents the complete persisted state of Mofi's profile chronicle.
type State struct {
	Oracle OracleState   `json:"oracle"`
	Raid   RaidState     `json:"raid"`
	Ledger []LedgerEntry `json:"ledger"`
}

// OracleState stores today's Daily Arcane Oracle roll and omen.
type OracleState struct {
	Date      string `json:"date"`
	Roll      int    `json:"roll"`
	Title     string `json:"title"`
	Narrative string `json:"narrative"`
	Effect    string `json:"effect"`
}

// RaidState tracks the active Community Raid World Boss and past slayers.
type RaidState struct {
	EncounterNumber int               `json:"encounter_number"`
	BossID          string            `json:"boss_id"`
	BossName        string            `json:"boss_name"`
	BossTitle       string            `json:"boss_title"`
	BossLore        string            `json:"boss_lore"`
	CurrentHP       int               `json:"current_hp"`
	MaxHP           int               `json:"max_hp"`
	TotalDefeated   int               `json:"total_defeated"`
	LastStrike      *StrikeRecord     `json:"last_strike,omitempty"`
	RecentStrikes   map[string]string `json:"recent_strikes,omitempty"`
	Slayers         []SlayerRecord    `json:"slayers"`
}

// StrikeRecord captures the latest strike against the active boss.
type StrikeRecord struct {
	User    string `json:"user"`
	Roll    int    `json:"roll"`
	Damage  int    `json:"damage"`
	Crit    bool   `json:"crit"`
	Summary string `json:"summary"`
	Date    string `json:"date"`
}

// SlayerRecord captures a champion who landed a killing blow on a boss.
type SlayerRecord struct {
	EncounterNumber int    `json:"encounter_number"`
	BossName        string `json:"boss_name"`
	User            string `json:"user"`
	Roll            int    `json:"roll"`
	Damage          int    `json:"damage"`
	Date            string `json:"date"`
}

// LedgerEntry captures a visitor's d20 roll and greeting in the Wayfarer's Ledger.
type LedgerEntry struct {
	User      string `json:"user"`
	Roll      int    `json:"roll"`
	FateTitle string `json:"fate_title"`
	Message   string `json:"message"`
	Date      string `json:"date"`
}

// Load reads and parses the JSON state file from disk.
func Load(path string) (*State, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read state %s: %w", path, err)
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("decode state %s: %w", path, err)
	}
	if s.Raid.RecentStrikes == nil {
		s.Raid.RecentStrikes = make(map[string]string)
	}
	return &s, nil
}

// Save writes the state atomically as formatted JSON.
func Save(path string, s *State) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir for state: %w", err)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temp state: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename state: %w", err)
	}
	return nil
}

// RollD20 returns a cryptographically random integer in [1, 20].
func RollD20() (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(20))
	if err != nil {
		return 0, fmt.Errorf("crypto roll d20: %w", err)
	}
	return int(n.Int64()) + 1, nil
}

// SanitizeUsername validates a GitHub handle and rejects unsafe characters.
func SanitizeUsername(u string) (string, error) {
	u = strings.TrimSpace(strings.TrimPrefix(u, "@"))
	if !validUsernameRe.MatchString(u) {
		return "", errors.New("invalid GitHub username")
	}
	return u, nil
}

// SanitizeText strips control characters, markdown table/link breakers, and HTML delimiters.
func SanitizeText(s string, maxLen int) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := false
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' || unicode.IsControl(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		switch r {
		case '|', '<', '>', '`', '[', ']':
			continue
		}
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	out := strings.TrimSpace(b.String())
	if maxLen > 0 {
		runes := []rune(out)
		if len(runes) > maxLen {
			out = strings.TrimSpace(string(runes[:maxLen-1])) + "…"
		}
	}
	return out
}

// ParseIssueNote extracts the visitor's note from a GitHub Issue Form body or plain body.
func ParseIssueNote(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	var captured []string
	inSection := false
	sawHeading := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "### ") {
			sawHeading = true
			if inSection {
				break
			}
			inSection = true
			continue
		}
		if inSection {
			if trimmed == "_No response_" {
				continue
			}
			if trimmed != "" {
				captured = append(captured, trimmed)
			}
		}
	}

	raw := strings.Join(captured, " ")
	if !sawHeading {
		raw = body
	}
	if strings.TrimSpace(raw) == "_No response_" {
		return ""
	}
	return SanitizeText(raw, 72)
}

// ApplyOracleRoll updates the Daily Arcane Oracle with a d20 roll for the given timestamp.
func ApplyOracleRoll(s *State, roll int, now time.Time) {
	entry := lore.LookupOracle(roll)
	s.Oracle = OracleState{
		Date:      now.UTC().Format("2006-01-02"),
		Roll:      entry.Roll,
		Title:     entry.Title,
		Narrative: entry.Narrative,
		Effect:    entry.Effect,
	}
}

// ApplyLedgerSign records a visitor's d20 roll in the Wayfarer's Ledger and builds an issue reply.
func ApplyLedgerSign(s *State, rawUser, rawMsg string, roll int, now time.Time) (LedgerEntry, string, error) {
	user, err := SanitizeUsername(rawUser)
	if err != nil {
		return LedgerEntry{}, "", err
	}
	if roll < 1 {
		roll = 1
	} else if roll > 20 {
		roll = 20
	}

	note := SanitizeText(rawMsg, 72)
	if note == "" {
		note = "Signed the tavern ledger in passing."
	}

	badge, fateTitle, flavor := lore.LedgerFate(roll)
	entry := LedgerEntry{
		User:      user,
		Roll:      roll,
		FateTitle: fateTitle,
		Message:   note,
		Date:      now.UTC().Format("2006-01-02"),
	}

	updated := make([]LedgerEntry, 0, MaxLedgerEntries)
	updated = append(updated, entry)
	for _, existing := range s.Ledger {
		if len(updated) >= MaxLedgerEntries {
			break
		}
		updated = append(updated, existing)
	}
	s.Ledger = updated

	reply := fmt.Sprintf(
		"### 🎲 Wayfarer's Ledger — Fate Sealed\n\n"+
			"Welcome to the tavern, **@%s**!\n\n"+
			"- **Roll:** `%d` (d20) — **%s · %s**\n"+
			"- **Omen:** %s\n"+
			"- **Inscribed Note:** %q\n\n"+
			"Your name has been inscribed on [the profile ledger](https://github.com/moficodes/moficodes#the-wayfarers-ledger).",
		user, roll, badge, fateTitle, flavor, note,
	)
	return entry, reply, nil
}

// ApplyBossStrike applies a raid attack to the current World Boss and handles defeat/respawn.
func ApplyBossStrike(s *State, rawUser, rawCry string, roll int, now time.Time, enforceCooldown bool) (string, bool, error) {
	user, err := SanitizeUsername(rawUser)
	if err != nil {
		return "", false, err
	}
	if s.Raid.RecentStrikes == nil {
		s.Raid.RecentStrikes = make(map[string]string)
	}

	nowUTC := now.UTC()
	userKey := strings.ToLower(user)
	if enforceCooldown && userKey != OwnerHandle {
		if tsStr, ok := s.Raid.RecentStrikes[userKey]; ok {
			if prev, parseErr := time.Parse(time.RFC3339, tsStr); parseErr == nil {
				remaining := StrikeCooldown - nowUTC.Sub(prev)
				if remaining > 0 {
					mins := int(remaining.Round(time.Second).Minutes())
					if mins < 1 {
						mins = 1
					}
					reply := fmt.Sprintf(
						"### 🕯️ Rest by the Hearth, @%s\n\n"+
							"Your blade is still cooling from your last strike against **%s**.\n\n"+
							"Catch your breath for ~**%d minute(s)** before leaping back into the fray!",
						user, s.Raid.BossName, mins,
					)
					return reply, false, nil
				}
			}
		}
	}

	if roll < 1 {
		roll = 1
	} else if roll > 20 {
		roll = 20
	}

	damage, crit := lore.StrikeDamage(roll)
	prevBossName := s.Raid.BossName
	prevEncounter := s.Raid.EncounterNumber
	newHP := s.Raid.CurrentHP - damage
	defeated := newHP <= 0
	if newHP < 0 {
		newHP = 0
	}

	summary, narrative := lore.StrikeFlavor(roll, damage, defeated, prevBossName)
	cry := SanitizeText(rawCry, 60)

	// Prune stale cooldown entries and record this strike.
	for k, v := range s.Raid.RecentStrikes {
		if t, err := time.Parse(time.RFC3339, v); err != nil || nowUTC.Sub(t) > 24*time.Hour {
			delete(s.Raid.RecentStrikes, k)
		}
	}
	s.Raid.RecentStrikes[userKey] = nowUTC.Format(time.RFC3339)

	dateStr := nowUTC.Format("2006-01-02")
	s.Raid.LastStrike = &StrikeRecord{
		User:    user,
		Roll:    roll,
		Damage:  damage,
		Crit:    crit,
		Summary: summary,
		Date:    dateStr,
	}

	if !defeated {
		s.Raid.CurrentHP = newHP
		cryLine := ""
		if cry != "" {
			cryLine = fmt.Sprintf("- **Battle Cry:** %q\n", cry)
		}
		reply := fmt.Sprintf(
			"### ⚔️ Community Raid — Strike Landed!\n\n"+
				"**@%s** charged **%s** (Encounter #%d)!\n\n"+
				"- **Roll:** `%d` (d20)\n"+
				"- **Damage Dealt:** **%d HP** (%s)\n"+
				"%s"+
				"- **Remaining Boss HP:** `%d / %d HP`\n\n"+
				"%s",
			user, prevBossName, prevEncounter, roll, damage, summary, cryLine, s.Raid.CurrentHP, s.Raid.MaxHP, narrative,
		)
		return reply, true, nil
	}

	// Boss defeated: record champion and summon the next beast in rotation.
	s.Raid.TotalDefeated++
	slayer := SlayerRecord{
		EncounterNumber: prevEncounter,
		BossName:        prevBossName,
		User:            user,
		Roll:            roll,
		Damage:          damage,
		Date:            dateStr,
	}
	slayers := make([]SlayerRecord, 0, MaxSlayerRecords)
	slayers = append(slayers, slayer)
	for _, existing := range s.Raid.Slayers {
		if len(slayers) >= MaxSlayerRecords {
			break
		}
		slayers = append(slayers, existing)
	}
	s.Raid.Slayers = slayers

	next := lore.NextBoss(s.Raid.BossID)
	s.Raid.EncounterNumber = prevEncounter + 1
	s.Raid.BossID = next.ID
	s.Raid.BossName = next.Name
	s.Raid.BossTitle = next.Title
	s.Raid.BossLore = next.Lore
	s.Raid.CurrentHP = next.MaxHP
	s.Raid.MaxHP = next.MaxHP

	reply := fmt.Sprintf(
		"### 🏆 KILLING BLOW — %s VANQUISHED!\n\n"+
			"Hail **@%s**, Champion of Encounter #%d!\n\n"+
			"- **Roll:** `%d` (d20) — **%d damage**\n"+
			"- **Chronicle:** %s\n\n"+
			"Your name has been etched into the **Hall of Slayers**.\n\n"+
			"---\n"+
			"**A new tremor shakes the realm…** Encounter #%d begins: **%s** (*%s*) enters with **%d / %d HP**!",
		prevBossName, user, prevEncounter, roll, damage, narrative,
		s.Raid.EncounterNumber, next.Name, next.Title, next.MaxHP, next.MaxHP,
	)
	return reply, true, nil
}
