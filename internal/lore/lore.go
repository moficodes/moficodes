// Package lore holds the high-fantasy and cloud-native encounter tables,
// world bosses, and dice outcome flavor used by the profile chronicle.
package lore

import "fmt"

// OracleEntry represents one d20 result on the Daily Arcane Oracle table.
type OracleEntry struct {
	Roll      int
	Title     string
	Narrative string
	Effect    string
}

// BossTemplate defines a mythic cloud-native beast for the Community Raid.
type BossTemplate struct {
	ID    string
	Name  string
	Title string
	Lore  string
	MaxHP int
}

// OracleTable contains all 20 encounters mapped 1-to-1 with a d20 roll.
var OracleTable = []OracleEntry{
	{
		Roll:      1,
		Title:     "The cursed indentation of abyssal YAML",
		Narrative: "One wandering tab broke the manifest at midnight and sent three deployments into CrashLoopBackOff.",
		Effect:    "Check your spacing twice before you run kubectl apply.",
	},
	{
		Roll:      2,
		Title:     "Toll of the forgotten readiness probe",
		Narrative: "The citadel gates opened before the wardens woke, and pilgrims poured into an empty courtyard.",
		Effect:    "Give every new container time to warm up before taking traffic.",
	},
	{
		Roll:      3,
		Title:     "Whisper of the unbounded context",
		Narrative: "An apprentice spirit read forty volumes of lore in one breath and forgot why it entered the archive.",
		Effect:    "Trim your context window and bind strict deadlines.",
	},
	{
		Roll:      4,
		Title:     "Drift in the clockwork meridian",
		Narrative: "Two brass astrolabes on neighboring nodes disagreed by three seconds and raised false alarms across the watchtower.",
		Effect:    "Sync node clocks before you trust distributed logs.",
	},
	{
		Roll:      5,
		Title:     "The cauldron of unclosed channels",
		Narrative: "Ten thousand goroutines waited in twilight and held onto memory that no caller would ever read.",
		Effect:    "Pass a context everywhere and close every channel.",
	},
	{
		Roll:      6,
		Title:     "Mists of the cold-start marsh",
		Narrative: "A heavy container galleon crawled through image pulls while travelers waited at the pier.",
		Effect:    "Keep your base images small and your warm pools ready.",
	},
	{
		Roll:      7,
		Title:     "Skepticism of the Etcd sentinel",
		Narrative: "The quorum elders paused mid-council after a sudden disk write spike shook the stone foundation.",
		Effect:    "Guard the control plane's disk speed like a relic.",
	},
	{
		Roll:      8,
		Title:     "Barter at the grand bazaar",
		Narrative: "Eleven microservices haggled over gRPC tributes until a cartographer traced the delay to one chatty service.",
		Effect:    "OpenTelemetry lights up the darkest bazaar alley.",
	},
	{
		Roll:      9,
		Title:     "Trial of the unpinned dependency",
		Narrative: "An upstream rune library shifted overnight, broke a minor spell, and woke the on-call paladin.",
		Effect:    "Pin your checksums and keep builds reproducible.",
	},
	{
		Roll:      10,
		Title:     "Steady watch on the node frontier",
		Narrative: "The cluster hummed in quiet balance. CPU tides rose and fell cleanly under watchful autoscalers.",
		Effect:    "Calm operations beat clever heroics.",
	},
	{
		Roll:      11,
		Title:     "The sandbox cartographer's truce",
		Narrative: "An untrusted code conjurer swung wild blades inside a gVisor crystal ward and harmed nothing beyond the glass.",
		Effect:    "Strong isolation lets autonomous agents run without fear.",
	},
	{
		Roll:      12,
		Title:     "Clean cut of the worktree guild",
		Narrative: "Four artificers built features in parallel Git worktrees under Scion's banner without a single merge clash.",
		Effect:    "Give each agent its own workspace and conflicts vanish.",
	},
	{
		Roll:      13,
		Title:     "Respite of the in-place resize",
		Narrative: "A strained pod took on extra memory mid-battle and never dropped an active connection.",
		Effect:    "In-place resizing spares the realm unnecessary restarts.",
	},
	{
		Roll:      14,
		Title:     "Lanterns of OpenTelemetry",
		Narrative: "Spans and traces lined up like constellations above the spire and exposed a hidden retry storm in seconds.",
		Effect:    "Clear traces turn guesswork into craft.",
	},
	{
		Roll:      15,
		Title:     "Harmony of the seven-spoked helm",
		Narrative: "The scheduler placed every pod across availability zones with zero evictions.",
		Effect:    "Good topology spread keeps the party standing together.",
	},
	{
		Roll:      16,
		Title:     "The warded guildhall's blessing",
		Narrative: "Least-privilege tokens appeared only when needed and left zero secrets carved on container walls.",
		Effect:    "Short-lived credentials foil even the sharpest shadow.",
	},
	{
		Roll:      17,
		Title:     "Triumph of the minimal Go binary",
		Narrative: "One static binary compiled in two seconds and rolled out cleanly to a hundred nodes.",
		Effect:    "Simple tools outlast clever abstractions.",
	},
	{
		Roll:      18,
		Title:     "Astral suspension of the idle swarm",
		Narrative: "Forty dormant agents saved their memory into snapshots via Agent Substrate and returned idle CPU to the node pool.",
		Effect:    "Sleep light and resume in under half a second when summoned.",
	},
	{
		Roll:      19,
		Title:     "Oration at the high citadel",
		Narrative: "A live Kubernetes and AI demo ran onstage without a single hiccup while the conference Wi-Fi held steady.",
		Effect:    "Rehearsed backups ward off stage gremlins.",
	},
	{
		Roll:      20,
		Title:     "Convergence of the celestial control plane",
		Narrative: "Snapshot teleportation, warded sandboxes, and zero-downtime rollouts aligned across the entire realm.",
		Effect:    "You gain advantage on every deploy, demo, and crit roll today.",
	},
}

// Bosses defines the rotating roster of Mythic Cloud-Native Beasts.
var Bosses = []BossTemplate{
	{
		ID:    "oomkill-hydra",
		Name:  "The OOMKill Hydra",
		Title: "Scourge of unbounded heaps",
		Lore:  "Cut down one memory-leaking container and two more wake in CrashLoopBackOff.",
		MaxHP: 100,
	},
	{
		ID:    "cascading-timeout-lich",
		Name:  "The Cascading-Timeout Lich",
		Title: "Sovereign of lingering retries",
		Lore:  "Its slow poison creeps across every upstream call until the realm freezes.",
		MaxHP: 120,
	},
	{
		ID:    "unbounded-agent-chimera",
		Name:  "The Unbounded-Agent Chimera",
		Title: "Swarm of runaway prompts",
		Lore:  "An unwarded pack of autonomous agents multiplies across the node pool.",
		MaxHP: 110,
	},
	{
		ID:    "split-brain-wyrm",
		Name:  "The Split-Brain Wyrm",
		Title: "Rival of the quorum",
		Lore:  "Two crowned heads each swear by fire and frost that they hold the true etcd ledger.",
		MaxHP: 130,
	},
	{
		ID:    "orphaned-pod-leviathan",
		Name:  "The Orphaned-Pod Leviathan",
		Title: "Drifter of forgotten namespaces",
		Lore:  "It coils beneath neglected clusters and devours idle CPU in the dark.",
		MaxHP: 105,
	},
	{
		ID:    "abyssal-yaml-gargoyle",
		Name:  "The Abyssal YAML Gargoyle",
		Title: "Sentinel of misaligned tabs",
		Lore:  "Carved from brittle indentation and broken anchors, it topples midnight deploys.",
		MaxHP: 95,
	},
}

// LookupOracle returns the OracleEntry for a d20 roll (clamped to 1..20).
func LookupOracle(roll int) OracleEntry {
	if roll < 1 {
		roll = 1
	} else if roll > len(OracleTable) {
		roll = len(OracleTable)
	}
	return OracleTable[roll-1]
}

// NextBoss returns the next BossTemplate in rotation after currentID.
func NextBoss(currentID string) BossTemplate {
	for i, b := range Bosses {
		if b.ID == currentID {
			return Bosses[(i+1)%len(Bosses)]
		}
	}
	return Bosses[0]
}

// LedgerFate maps a d20 roll to a badge, title, and flavor line for the Wayfarer's Ledger.
func LedgerFate(roll int) (badge, title, flavor string) {
	switch {
	case roll >= 20:
		return "NAT 20", "Mythic rollout", "The astrolabe chimes in gold. Zero-downtime grace and advantage on your next adventure."
	case roll >= 16:
		return "HIGH ROLL", "Arcane mastery", "Your runes align cleanly, and the cluster wardens salute at the gate."
	case roll >= 10:
		return "STEADY", "Safe passage", "A steady stride across the cloud-native frontier. The hearth welcomes you."
	case roll >= 2:
		return "GLANCING", "Weathered traveler", "A minor retry storm clipped your cloak, yet you reached the tavern intact."
	default:
		return "NAT 1", "Cursed YAML", "You tripped over a stray tab on the threshold. The innkeeper pours you a mug anyway."
	}
}

// StrikeDamage computes raid damage from a d20 roll (Nat 20 crits for 30; Nat 1 grazes for 1).
func StrikeDamage(roll int) (damage int, crit bool) {
	switch {
	case roll >= 20:
		return 30, true
	case roll <= 1:
		return 1, false
	default:
		return roll, false
	}
}

// StrikeFlavor formats a crisp high-fantasy combat outcome for issue replies and SVG footers.
func StrikeFlavor(roll, damage int, defeated bool, bossName string) (summary, narrative string) {
	switch {
	case defeated && roll >= 20:
		return fmt.Sprintf("Critical killing blow for %d damage.", damage),
			fmt.Sprintf("A critical strike shattered %s in a burst of golden sparks.", bossName)
	case defeated:
		return fmt.Sprintf("Final blow for %d damage.", damage),
			fmt.Sprintf("You felled %s and restored peace to the cluster.", bossName)
	case roll >= 20:
		return fmt.Sprintf("Critical hit for %d damage.", damage),
			fmt.Sprintf("Natural 20. Your blade cut deep into %s for %d critical damage.", bossName, damage)
	case roll >= 14:
		return fmt.Sprintf("Heavy strike for %d damage.", damage),
			fmt.Sprintf("A resonant blow staggered %s for %d damage.", bossName, damage)
	case roll >= 6:
		return fmt.Sprintf("Solid hit for %d damage.", damage),
			fmt.Sprintf("You pressed the assault and carved %d HP off %s.", damage, bossName)
	case roll >= 2:
		return fmt.Sprintf("Glancing blow for %d damage.", damage),
			fmt.Sprintf("A glancing strike nicked %s's armor for %d damage.", bossName, damage)
	default:
		return "Nat 1, grazed for 1 damage.",
			fmt.Sprintf("Natural 1. Your gauntlet sparked against a stray YAML brace and grazed %s for 1 chip damage.", bossName)
	}
}
