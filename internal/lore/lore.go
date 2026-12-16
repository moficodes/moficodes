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
		Title:     "The Cursed Indentation of Abyssal YAML",
		Narrative: "A single wandering tab fractured the ancient manifest at midnight, scattering three deployments into CrashLoopBackOff.",
		Effect:    "Omen: Verify your spacing twice before casting kubectl apply.",
	},
	{
		Roll:      2,
		Title:     "Toll of the Forgotten Readiness Probe",
		Narrative: "The citadel gates swung open before the wardens awoke; pilgrims poured into an uninitialized courtyard.",
		Effect:    "Omen: Grant every newborn actor time to kindle its hearth.",
	},
	{
		Roll:      3,
		Title:     "Whisper of the Unbounded Context",
		Narrative: "An eager apprentice spirit consumed forty scroll-volumes of lore in one breath, forgetting why it entered the archive.",
		Effect:    "Omen: Trim thy token hoard and bind strict deadlines.",
	},
	{
		Roll:      4,
		Title:     "Drift in the Clockwork Meridian",
		Narrative: "Two brass astrolabes on neighboring nodes disagreed by three seconds, sparking phantom alerts across the watchtower.",
		Effect:    "Omen: Synchronize thy chronometers before trusting distributed logs.",
	},
	{
		Roll:      5,
		Title:     "The Leaky Cauldron of Unclosed Channels",
		Narrative: "Ten thousand goroutines lingered in twilight wait, clutching memory sigils that no caller would ever read.",
		Effect:    "Omen: Pass a context everywhere; leave no channel orphaned.",
	},
	{
		Roll:      6,
		Title:     "Mists of the Cold-Start Marsh",
		Narrative: "A heavy container galleon slogged through image pulls while impatient travelers drummed their gauntlets at the pier.",
		Effect:    "Omen: Keep thy base images lean and thy warm pools ready.",
	},
	{
		Roll:      7,
		Title:     "Skepticism of the Etcd Sentinel",
		Narrative: "The quorum elders paused mid-council to debate a sudden I/O spike beneath the stone foundation.",
		Effect:    "Omen: Guard the control plane's disk speed as a sacred relic.",
	},
	{
		Roll:      8,
		Title:     "Barter at the Grand Bazaar",
		Narrative: "Eleven microservices haggled over gRPC tributes; one cartographer finally traced the latency to a chatty cart.",
		Effect:    "Omen: OpenTelemetry illuminates the darkest bazaar alley.",
	},
	{
		Roll:      9,
		Title:     "Trial of the Unpinned Dependency",
		Narrative: "An upstream rune-library shifted overnight, altering a minor incantation and waking the on-call paladin.",
		Effect:    "Omen: Lock thy checksums and honor reproducible builds.",
	},
	{
		Roll:      10,
		Title:     "Steady Watch on the Node Frontier",
		Narrative: "The cluster hummed in quiet equilibrium; CPU tides rose and ebbed cleanly beneath watchful horizontal scalers.",
		Effect:    "Omen: Boring operations are the highest form of wizardry.",
	},
	{
		Roll:      11,
		Title:     "The Sandbox Cartographer's Truce",
		Narrative: "An untrusted code-conjurer ran wild inside a gVisor crystal ward, harmlessly testing blades against enchanted glass.",
		Effect:    "Omen: Strong isolation lets autonomous agents roam without fear.",
	},
	{
		Roll:      12,
		Title:     "Clean Cut of the Worktree Guild",
		Narrative: "Four autonomous artificers forged features in parallel Git worktrees under Scion's banner without a single merge clash.",
		Effect:    "Omen: Give every agent its own anvil and watch velocity soar.",
	},
	{
		Roll:      13,
		Title:     "Respite of the In-Place Resize",
		Narrative: "A strained pod drank deep of extra memory mid-battle without dropping a single active connection.",
		Effect:    "Omen: Dynamic resizing spares the realm unnecessary restarts.",
	},
	{
		Roll:      14,
		Title:     "Lanterns of the Open Telemetry",
		Narrative: "Every span and trace aligned like constellations above the Gothic spire, pinpointing a subtle retry storm in seconds.",
		Effect:    "Omen: Clarity of sight turns guesswork into craft.",
	},
	{
		Roll:      15,
		Title:     "Harmony of the Seven-Spoked Helm",
		Narrative: "Pod scheduling flowed across availability zones like brass gears oiled with starlight; zero evictions sounded.",
		Effect:    "Omen: Well-tuned affinity rules keep the party standing together.",
	},
	{
		Roll:      16,
		Title:     "The Warded Guildhall's Blessing",
		Narrative: "Least-privilege tokens materialized only when needed, leaving zero stray secrets carved upon container walls.",
		Effect:    "Omen: Ephemeral credentials foil even the cleverest shadow.",
	},
	{
		Roll:      17,
		Title:     "Triumph of the Minimal Go Binary",
		Narrative: "A single statically linked artifact compiled in two heartbeats and deployed cleanly across a hundred nodes.",
		Effect:    "Omen: Simplicity endures long after clever abstractions rust.",
	},
	{
		Roll:      18,
		Title:     "Astral Suspension of the Idle Swarm",
		Narrative: "Forty dormant agents folded their memory into crystal snapshots via Agent Substrate, returning vast CPU to the pool.",
		Effect:    "Omen: Sleep lightly; awaken in under half a second when summoned.",
	},
	{
		Roll:      19,
		Title:     "Oration at the High Citadel",
		Narrative: "A live Kubernetes & AI demo unfolded onstage without a hiccup as the cluster gods smiled upon the Wi-Fi.",
		Effect:    "Omen: Preparation and backup recordings ward off stage gremlins.",
	},
	{
		Roll:      20,
		Title:     "Convergence of the Celestial Control Plane",
		Narrative: "Astral teleportation, warded agent sandboxes, and zero-downtime rollouts aligned in golden perfection across the realm.",
		Effect:    "Mythic Boon: Gain Advantage on all deploys, demos, and crit rolls today.",
	},
}

// Bosses defines the rotating roster of Mythic Cloud-Native Beasts.
var Bosses = []BossTemplate{
	{
		ID:    "oomkill-hydra",
		Name:  "The OOMKill Hydra",
		Title: "Scourge of Unbounded Heaps",
		Lore:  "Sever one memory-leaking container and two more awaken in CrashLoopBackOff.",
		MaxHP: 100,
	},
	{
		ID:    "cascading-timeout-lich",
		Name:  "The Cascading-Timeout Lich",
		Title: "Sovereign of Lingering Retries",
		Lore:  "Its necrotic latency creeps across every upstream service until the realm freezes.",
		MaxHP: 120,
	},
	{
		ID:    "unbounded-agent-chimera",
		Name:  "The Unbounded-Agent Chimera",
		Title: "Swarm of Runaway Prompts",
		Lore:  "An unwarded pack of autonomous agents multiplying unchecked across the node pool.",
		MaxHP: 110,
	},
	{
		ID:    "split-brain-wyrm",
		Name:  "The Split-Brain Wyrm",
		Title: "Rival of the Quorum",
		Lore:  "Two crowned heads each swear by fire and frost that they hold the true etcd ledger.",
		MaxHP: 130,
	},
	{
		ID:    "orphaned-pod-leviathan",
		Name:  "The Orphaned-Pod Leviathan",
		Title: "Drifter of Forgotten Namespaces",
		Lore:  "Coiling silently beneath neglected clusters, devouring idle CPU in the dark.",
		MaxHP: 105,
	},
	{
		ID:    "abyssal-yaml-gargoyle",
		Name:  "The Abyssal YAML Gargoyle",
		Title: "Sentinel of Misaligned Tabs",
		Lore:  "Carved of brittle indentation and cursed anchors, toppling midnight deploys.",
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
		return "NAT 20", "Mythic Rollout", "The astrolabe chimes in pure gold! Zero-downtime grace and advantage on your next adventure."
	case roll >= 16:
		return "HIGH ROLL", "Arcane Mastery", "Your runes align cleanly — the cluster wardens salute as you pass the gate."
	case roll >= 10:
		return "STEADY", "Safe Passage", "A crisp, reliable stride across the cloud-native frontier; the hearth welcomes you."
	case roll >= 2:
		return "GLANCING", "Weathered Traveler", "A minor retry storm clipped your cloak, yet you reached the tavern with tales intact."
	default:
		return "NAT 1", "Cursed YAML", "You tripped over a stray tab on the threshold! Still, the innkeeper pours you a mug anyway."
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
		return fmt.Sprintf("CRITICAL KILLING BLOW for %d dmg!", damage),
			fmt.Sprintf("A radiant critical strike shattered %s in a shower of golden sparks!", bossName)
	case defeated:
		return fmt.Sprintf("Delivered the final blow for %d dmg!", damage),
			fmt.Sprintf("With a decisive strike, you felled %s and restored peace to the cluster!", bossName)
	case roll >= 20:
		return fmt.Sprintf("CRITICAL HIT for %d dmg!", damage),
			fmt.Sprintf("Natural 20! Your blade cleaved deep into %s for %d critical damage.", bossName, damage)
	case roll >= 14:
		return fmt.Sprintf("Heavy strike for %d dmg", damage),
			fmt.Sprintf("A clean, resonant blow staggered %s for %d damage.", bossName, damage)
	case roll >= 6:
		return fmt.Sprintf("Solid hit for %d dmg", damage),
			fmt.Sprintf("You pressed the assault, carving %d HP off %s.", damage, bossName)
	case roll >= 2:
		return fmt.Sprintf("Glancing blow for %d dmg", damage),
			fmt.Sprintf("A glancing strike nicked %s's armor for %d damage.", bossName, damage)
	default:
		return "Nat 1 — grazed for 1 dmg",
			fmt.Sprintf("Natural 1! Your gauntlet sparked against a stray YAML brace, grazing %s for 1 chip damage.", bossName)
	}
}
