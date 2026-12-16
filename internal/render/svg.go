// Package render generates dual-theme Gothic high-fantasy SVGs and updates
// dynamic sections in README.md.
package render

import (
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/moficodes/moficodes/internal/state"
)

// Theme defines the visual palette for Dark (Obsidian Grimoire) and Light (Illuminated Vellum).
type Theme struct {
	Name          string
	BgTop         string
	BgBottom      string
	Surface       string
	SurfaceAlt    string
	Gold          string
	GoldBright    string
	GoldDim       string
	Ink           string
	InkMuted      string
	Crimson       string
	CrimsonBright string
	Teal          string
	TrackBg       string
	ShadowOpacity string
}

var (
	ThemeDark = Theme{
		Name:          "dark",
		BgTop:         "#0D1017",
		BgBottom:      "#171322",
		Surface:       "#13111C",
		SurfaceAlt:    "#1B1727",
		Gold:          "#D4AF37",
		GoldBright:    "#F2D272",
		GoldDim:       "#7A6427",
		Ink:           "#F0E8D5",
		InkMuted:      "#B5AA95",
		Crimson:       "#8E2434",
		CrimsonBright: "#D64D62",
		Teal:          "#43A897",
		TrackBg:       "#0A0810",
		ShadowOpacity: "0.45",
	}

	ThemeLight = Theme{
		Name:          "light",
		BgTop:         "#FAF5EA",
		BgBottom:      "#EFE5D0",
		Surface:       "#FBF7EE",
		SurfaceAlt:    "#F2E8D4",
		Gold:          "#9A7225",
		GoldBright:    "#B88B32",
		GoldDim:       "#C8B07B",
		Ink:           "#231E1A",
		InkMuted:      "#5B5144",
		Crimson:       "#882232",
		CrimsonBright: "#B3394A",
		Teal:          "#256D62",
		TrackBg:       "#E2D6BE",
		ShadowOpacity: "0.18",
	}
)

const (
	serifFont = "Georgia, 'Palatino Linotype', 'Book Antiqua', Palatino, serif"
	monoFont  = "'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace"
)

// WriteAllSVGs renders all 12 dual-theme SVG assets into assetsDir.
func WriteAllSVGs(assetsDir string, s *state.State) error {
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return fmt.Errorf("create assets dir: %w", err)
	}

	themes := []Theme{ThemeDark, ThemeLight}
	for _, th := range themes {
		files := map[string]string{
			fmt.Sprintf("banner-%s.svg", th.Name):     RenderBanner(th),
			fmt.Sprintf("divider-%s.svg", th.Name):    RenderDivider(th),
			fmt.Sprintf("oracle-%s.svg", th.Name):     RenderOracle(th, s.Oracle),
			fmt.Sprintf("boss-%s.svg", th.Name):       RenderBoss(th, s.Raid),
			fmt.Sprintf("btn-ledger-%s.svg", th.Name): RenderButton(th, "ROLL A D20 & SIGN THE LEDGER", false),
			fmt.Sprintf("btn-strike-%s.svg", th.Name): RenderButton(th, "STRIKE THE BEAST (ROLL 1D20)", true),
		}
		for name, content := range files {
			p := filepath.Join(assetsDir, name)
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", p, err)
			}
		}
	}
	return nil
}

// RenderBanner creates the 900x280 hero crest fusing a rotating brass astrolabe with the 7-spoked Kubernetes helm.
func RenderBanner(t Theme) string {
	// Generate 24 astrolabe degree ticks around (145, 140) at radius 98..106.
	var ticks strings.Builder
	for i := 0; i < 24; i++ {
		deg := float64(i) * 15.0
		rad := deg * math.Pi / 180.0
		rIn := 96.0
		if i%3 == 0 {
			rIn = 90.0
		}
		rOut := 104.0
		x1 := 145.0 + rIn*math.Cos(rad)
		y1 := 140.0 + rIn*math.Sin(rad)
		x2 := 145.0 + rOut*math.Cos(rad)
		y2 := 140.0 + rOut*math.Sin(rad)
		strokeW := "1"
		if i%6 == 0 {
			strokeW = "2"
		}
		fmt.Fprintf(&ticks, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%s" opacity="0.85"/>`,
			x1, y1, x2, y2, t.Gold, strokeW)
	}

	// Generate 7-spoked Kubernetes helm geometry centered at (145, 140).
	var spokes strings.Builder
	var heptagonPts strings.Builder
	for i := 0; i < 7; i++ {
		deg := -90.0 + float64(i)*(360.0/7.0)
		rad := deg * math.Pi / 180.0
		// Heptagon inner polyhedron vertex
		hx := 145.0 + 36.0*math.Cos(rad)
		hy := 140.0 + 36.0*math.Sin(rad)
		if i > 0 {
			heptagonPts.WriteByte(' ')
		}
		fmt.Fprintf(&heptagonPts, "%.2f,%.2f", hx, hy)

		// Spoke from inner hub (r=16) to outer handle tip (r=64)
		x1 := 145.0 + 16.0*math.Cos(rad)
		y1 := 140.0 + 16.0*math.Sin(rad)
		x2 := 145.0 + 64.0*math.Cos(rad)
		y2 := 140.0 + 64.0*math.Sin(rad)
		tx := 145.0 + 66.0*math.Cos(rad)
		ty := 140.0 + 66.0*math.Sin(rad)
		fmt.Fprintf(&spokes,
			`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="3.2" stroke-linecap="round"/>`+
				`<circle cx="%.2f" cy="%.2f" r="3.4" fill="%s" stroke="%s" stroke-width="1.2"/>`,
			x1, y1, x2, y2, t.GoldBright, tx, ty, t.Surface, t.GoldBright)
	}

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 280" width="900" height="280" role="img" aria-label="Mofi Rahman — Developer Relations Engineer at Google">
  <defs>
    <linearGradient id="bg-%s" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
    <radialGradient id="halo-%s" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="%s" stop-opacity="0.22"/>
      <stop offset="65%%" stop-color="%s" stop-opacity="0.06"/>
      <stop offset="100%%" stop-color="%s" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="gold-grad-%s" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="50%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>

  <!-- Backdrop -->
  <rect x="2" y="2" width="896" height="276" rx="10" fill="url(#bg-%s)"/>

  <!-- Subtle Gothic Cathedral Tracery Background -->
  <g opacity="0.12" fill="none" stroke="%s" stroke-width="1">
    <path d="M 30 264 L 30 70 Q 145 14 260 70 L 260 264"/>
    <path d="M 48 264 L 48 84 Q 145 34 242 84 L 242 264"/>
    <path d="M 852 264 L 852 90 Q 775 40 698 90 L 698 264"/>
  </g>

  <!-- Outer Double Gothic Border -->
  <rect x="10" y="10" width="880" height="260" rx="8" fill="none" stroke="%s" stroke-width="1.6" opacity="0.88"/>
  <rect x="17" y="17" width="866" height="246" rx="5" fill="none" stroke="%s" stroke-width="0.9" opacity="0.55"/>

  <!-- Gothic Corner Filigree & Animated Starlight -->
  <g fill="none" stroke="%s" stroke-width="1.4">
    <path d="M 17 44 L 17 17 L 44 17 M 25 36 Q 25 25 36 25"/>
    <path d="M 856 17 L 883 17 L 883 44 M 864 25 Q 875 25 875 36"/>
    <path d="M 17 236 L 17 263 L 44 263 M 25 244 Q 25 255 36 255"/>
    <path d="M 856 263 L 883 263 L 883 236 M 864 255 Q 875 255 875 244"/>
  </g>
  <g fill="%s">
    <polygon points="27,27 30,23 33,27 30,31">
      <animate attributeName="opacity" values="0.35;1;0.35" dur="4.2s" repeatCount="indefinite"/>
    </polygon>
    <polygon points="867,27 870,23 873,27 870,31">
      <animate attributeName="opacity" values="1;0.35;1" dur="4.2s" repeatCount="indefinite"/>
    </polygon>
    <polygon points="27,253 30,249 33,253 30,257">
      <animate attributeName="opacity" values="0.9;0.3;0.9" dur="5s" repeatCount="indefinite"/>
    </polygon>
    <polygon points="867,253 870,249 873,253 870,257">
      <animate attributeName="opacity" values="0.3;0.9;0.3" dur="5s" repeatCount="indefinite"/>
    </polygon>
  </g>

  <!-- Arcane Astrolabe Aura -->
  <circle cx="145" cy="140" r="118" fill="url(#halo-%s)"/>

  <!-- Rotating Outer Brass Astrolabe Ring -->
  <g>
    <animateTransform attributeName="transform" type="rotate" from="0 145 140" to="360 145 140" dur="90s" repeatCount="indefinite"/>
    <circle cx="145" cy="140" r="104" fill="none" stroke="%s" stroke-width="1.4" opacity="0.85"/>
    <circle cx="145" cy="140" r="92" fill="none" stroke="%s" stroke-width="0.9" stroke-dasharray="4 5" opacity="0.65"/>
    %s
    <!-- Cardinal Diamond Pointers -->
    <polygon points="145,30 149,36 145,42 141,36" fill="%s"/>
    <polygon points="145,238 149,244 145,250 141,244" fill="%s"/>
    <polygon points="35,140 41,136 47,140 41,144" fill="%s"/>
    <polygon points="243,140 249,136 255,140 249,144" fill="%s"/>
  </g>

  <!-- Counter-Rotating Inner Celestial & Clockwork Ring -->
  <g>
    <animateTransform attributeName="transform" type="rotate" from="360 145 140" to="0 145 140" dur="60s" repeatCount="indefinite"/>
    <circle cx="145" cy="140" r="76" fill="none" stroke="%s" stroke-width="1.2" stroke-dasharray="10 6" opacity="0.7"/>
    <rect x="91" y="86" width="108" height="108" fill="none" stroke="%s" stroke-width="0.8" opacity="0.38" transform="rotate(45 145 140)"/>
    <rect x="91" y="86" width="108" height="108" fill="none" stroke="%s" stroke-width="0.8" opacity="0.38"/>
  </g>

  <!-- Central 7-Spoked Kubernetes Helm & Polyhedral Core -->
  <g>
    <animateTransform attributeName="transform" type="rotate" from="0 145 140" to="360 145 140" dur="140s" repeatCount="indefinite"/>
    <circle cx="145" cy="140" r="52" fill="none" stroke="url(#gold-grad-%s)" stroke-width="5.2"/>
    <circle cx="145" cy="140" r="46" fill="none" stroke="%s" stroke-width="1" opacity="0.7"/>
    <polygon points="%s" fill="none" stroke="%s" stroke-width="1.2" opacity="0.65"/>
    %s
    <circle cx="145" cy="140" r="16" fill="%s" stroke="%s" stroke-width="2.6"/>
    <circle cx="145" cy="140" r="7" fill="%s">
      <animate attributeName="opacity" values="0.65;1;0.65" dur="3.4s" repeatCount="indefinite"/>
    </circle>
  </g>

  <!-- Vertical Filigree Separator -->
  <line x1="286" y1="42" x2="286" y2="238" stroke="%s" stroke-width="1" opacity="0.45"/>
  <polygon points="286,134 291,140 286,146 281,140" fill="%s" opacity="0.85"/>

  <!-- Hero Typography -->
  <text x="316" y="70" font-family="%s" font-size="11.5" letter-spacing="3.2" fill="%s" font-weight="bold">✦  CHRONICLES OF THE CLOUD-NATIVE REALM  ✦</text>
  <text x="316" y="122" font-family="%s" font-size="44" letter-spacing="3" fill="%s" font-weight="bold">MOFI RAHMAN</text>
  <text x="316" y="156" font-family="%s" font-size="16" fill="%s">Developer Relations Engineer @ Google  ·  Kubernetes &amp; Agent Substrate</text>

  <!-- Ornamental Rule -->
  <line x1="316" y1="176" x2="564" y2="176" stroke="%s" stroke-width="1" opacity="0.65"/>
  <polygon points="574,171 579,176 574,181 569,176" fill="%s"/>
  <line x1="584" y1="176" x2="846" y2="176" stroke="%s" stroke-width="1" opacity="0.65"/>

  <!-- Three Gilded Class / Domain Badges -->
  <g font-family="%s" font-size="11.5" font-weight="bold">
    <rect x="316" y="198" width="136" height="32" rx="4" fill="%s" stroke="%s" stroke-width="1.1"/>
    <text x="384" y="218" text-anchor="middle" fill="%s">◆ CRAFT: Go</text>

    <rect x="466" y="198" width="184" height="32" rx="4" fill="%s" stroke="%s" stroke-width="1.1"/>
    <text x="558" y="218" text-anchor="middle" fill="%s">◆ REALM: Agentic K8s</text>

    <rect x="664" y="198" width="182" height="32" rx="4" fill="%s" stroke="%s" stroke-width="1.1"/>
    <text x="755" y="218" text-anchor="middle" fill="%s">◆ LORE: High-Fantasy</text>
  </g>
</svg>
`,
		t.Name, t.BgTop, t.BgBottom,
		t.Name, t.Gold, t.Teal, t.BgTop,
		t.Name, t.GoldBright, t.Gold, t.GoldDim,
		t.Name,
		t.GoldDim,
		t.Gold, t.GoldDim,
		t.Gold,
		t.GoldBright,
		t.Name,
		t.Gold, t.GoldDim, ticks.String(),
		t.GoldBright, t.GoldBright, t.GoldBright, t.GoldBright,
		t.Teal, t.GoldDim, t.GoldDim,
		t.Name, t.GoldDim, heptagonPts.String(), t.Teal, spokes.String(),
		t.Surface, t.GoldBright, t.Teal,
		t.GoldDim, t.Gold,
		monoFont, t.Gold,
		serifFont, t.Ink,
		serifFont, t.InkMuted,
		t.GoldDim, t.Gold, t.GoldDim,
		monoFont,
		t.SurfaceAlt, t.GoldDim, t.GoldBright,
		t.SurfaceAlt, t.GoldDim, t.Ink,
		t.SurfaceAlt, t.GoldDim, t.CrimsonBright,
	)
}

// RenderDivider renders a 900x36 tapered Gothic filigree divider.
func RenderDivider(t Theme) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 36" width="900" height="36" role="presentation">
  <defs>
    <linearGradient id="div-l-%s" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%%" stop-color="%s" stop-opacity="0"/>
      <stop offset="100%%" stop-color="%s" stop-opacity="0.85"/>
    </linearGradient>
    <linearGradient id="div-r-%s" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%%" stop-color="%s" stop-opacity="0.85"/>
      <stop offset="100%%" stop-color="%s" stop-opacity="0"/>
    </linearGradient>
  </defs>
  <line x1="30" y1="18" x2="412" y2="18" stroke="url(#div-l-%s)" stroke-width="1.3"/>
  <line x1="488" y1="18" x2="870" y2="18" stroke="url(#div-r-%s)" stroke-width="1.3"/>
  <polygon points="424,18 430,14 436,18 430,22" fill="none" stroke="%s" stroke-width="1.1"/>
  <polygon points="464,18 470,14 476,18 470,22" fill="none" stroke="%s" stroke-width="1.1"/>
  <polygon points="450,5 462,18 450,31 438,18" fill="%s" stroke="%s" stroke-width="1.4"/>
  <polygon points="450,11 456,18 450,25 444,18" fill="%s"/>
</svg>
`,
		t.Name, t.Gold, t.Gold,
		t.Name, t.Gold, t.Gold,
		t.Name, t.Name,
		t.GoldDim, t.GoldDim,
		t.Surface, t.Gold,
		t.GoldBright,
	)
}

// RenderOracle renders the 900x195 Daily Arcane Oracle omen card with a vector d20.
func RenderOracle(t Theme, o state.OracleState) string {
	accent := t.GoldBright
	badgeText := "DAILY OMEN"
	if o.Roll == 1 {
		accent = t.CrimsonBright
		badgeText = "DIRE PORTENT · NAT 1"
	} else if o.Roll == 20 {
		accent = t.Teal
		badgeText = "MYTHIC BOON · NAT 20"
	}

	lines := wrapText(o.Narrative, 66, 3)
	var narrativeSVG strings.Builder
	for i, line := range lines {
		y := 106 + i*21
		fmt.Fprintf(&narrativeSVG, `<text x="194" y="%d" font-family="%s" font-size="14" fill="%s">%s</text>`,
			y, serifFont, t.Ink, html.EscapeString(line))
	}

	effectY := 106 + len(lines)*21 + 8
	if effectY < 156 {
		effectY = 156
	}

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 195" width="900" height="195" role="img" aria-label="Daily Arcane Oracle: %s">
  <defs>
    <linearGradient id="oracle-bg-%s" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>

  <rect x="2" y="2" width="896" height="191" rx="8" fill="url(#oracle-bg-%s)"/>
  <rect x="10" y="10" width="880" height="175" rx="6" fill="none" stroke="%s" stroke-width="1.3" opacity="0.8"/>
  <rect x="16" y="16" width="868" height="163" rx="4" fill="none" stroke="%s" stroke-width="0.8" opacity="0.45"/>

  <!-- Left Icosahedron (d20) Emblem -->
  <g transform="translate(98,98)">
    <circle cx="0" cy="0" r="64" fill="none" stroke="%s" stroke-width="0.9" stroke-dasharray="3 4" opacity="0.55">
      <animateTransform attributeName="transform" type="rotate" from="0" to="360" dur="48s" repeatCount="indefinite"/>
    </circle>
    <!-- Outer Hexagon of d20 -->
    <polygon points="0,-52 45,-26 45,26 0,52 -45,26 -45,-26" fill="%s" stroke="%s" stroke-width="2"/>
    <!-- Internal Icosahedron Facet Lines -->
    <polygon points="0,-32 30,18 -30,18" fill="none" stroke="%s" stroke-width="1.2" opacity="0.78"/>
    <line x1="0" y1="-52" x2="0" y2="-32" stroke="%s" stroke-width="1.1" opacity="0.7"/>
    <line x1="45" y1="-26" x2="0" y2="-32" stroke="%s" stroke-width="1" opacity="0.55"/>
    <line x1="-45" y1="-26" x2="0" y2="-32" stroke="%s" stroke-width="1" opacity="0.55"/>
    <line x1="45" y1="-26" x2="30" y2="18" stroke="%s" stroke-width="1" opacity="0.55"/>
    <line x1="-45" y1="-26" x2="-30" y2="18" stroke="%s" stroke-width="1" opacity="0.55"/>
    <line x1="45" y1="26" x2="30" y2="18" stroke="%s" stroke-width="1.1" opacity="0.7"/>
    <line x1="-45" y1="26" x2="-30" y2="18" stroke="%s" stroke-width="1.1" opacity="0.7"/>
    <line x1="0" y1="52" x2="30" y2="18" stroke="%s" stroke-width="1" opacity="0.55"/>
    <line x1="0" y1="52" x2="-30" y2="18" stroke="%s" stroke-width="1" opacity="0.55"/>
    <text x="0" y="9" text-anchor="middle" font-family="%s" font-size="25" font-weight="bold" fill="%s">%d</text>
  </g>

  <!-- Right Omen Content -->
  <text x="194" y="45" font-family="%s" font-size="11" letter-spacing="2" fill="%s" font-weight="bold">THE DAILY ARCANE ORACLE  ·  %s  ·  %s</text>
  <text x="194" y="76" font-family="%s" font-size="22" font-weight="bold" fill="%s">%s</text>
  %s
  <text x="194" y="%d" font-family="%s" font-size="13" font-style="italic" fill="%s">%s</text>
</svg>
`,
		html.EscapeString(o.Title),
		t.Name, t.Surface, t.SurfaceAlt,
		t.Name, t.Gold, t.GoldDim,
		accent,
		t.BgTop, accent,
		t.GoldDim,
		t.GoldDim, t.GoldDim, t.GoldDim, t.GoldDim, t.GoldDim, t.GoldDim, t.GoldDim, t.GoldDim, t.GoldDim,
		serifFont, accent, o.Roll,
		monoFont, accent, html.EscapeString(o.Date), badgeText,
		serifFont, t.GoldBright, html.EscapeString(o.Title),
		narrativeSVG.String(),
		effectY, serifFont, t.InkMuted, html.EscapeString(o.Effect),
	)
}

// RenderBoss renders the 900x220 Community Raid World Boss plaque and live HP bar.
func RenderBoss(t Theme, r state.RaidState) string {
	maxHP := r.MaxHP
	if maxHP <= 0 {
		maxHP = 100
	}
	curHP := r.CurrentHP
	if curHP < 0 {
		curHP = 0
	}
	if curHP > maxHP {
		curHP = maxHP
	}

	barMaxW := 812.0
	fillW := (float64(curHP) / float64(maxHP)) * barMaxW
	if curHP > 0 && fillW < 10 {
		fillW = 10
	}
	innerFillW := math.Max(0, fillW-4)

	footer := "No strikes landed yet — click below to roll 1d20 and draw first blood!"
	if r.LastStrike != nil && r.LastStrike.User != "" {
		footer = fmt.Sprintf("Last Strike: @%s rolled %d (%d dmg) — %s",
			r.LastStrike.User, r.LastStrike.Roll, r.LastStrike.Damage, r.LastStrike.Summary)
	}
	footer = truncateRunes(footer, 88)

	loreText := truncateRunes(r.BossLore, 88)

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 220" width="900" height="220" role="img" aria-label="World Boss: %s (%d/%d HP)">
  <defs>
    <linearGradient id="boss-bg-%s" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
    <linearGradient id="hp-fill-%s" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>

  <rect x="2" y="2" width="896" height="216" rx="8" fill="url(#boss-bg-%s)"/>
  <rect x="10" y="10" width="880" height="200" rx="6" fill="none" stroke="%s" stroke-width="1.4" opacity="0.85"/>
  <rect x="16" y="16" width="868" height="188" rx="4" fill="none" stroke="%s" stroke-width="0.8" opacity="0.45"/>

  <!-- Subtle Ember Pulse at Top Corners -->
  <circle cx="28" cy="28" r="3" fill="%s">
    <animate attributeName="opacity" values="0.4;1;0.4" dur="2.6s" repeatCount="indefinite"/>
  </circle>
  <circle cx="872" cy="28" r="3" fill="%s">
    <animate attributeName="opacity" values="1;0.4;1" dur="2.6s" repeatCount="indefinite"/>
  </circle>

  <!-- Header Strip -->
  <text x="44" y="46" font-family="%s" font-size="11.5" letter-spacing="2" fill="%s" font-weight="bold">RAID ENCOUNTER #%d  ·  %s</text>

  <rect x="708" y="28" width="148" height="26" rx="4" fill="%s" stroke="%s" stroke-width="1"/>
  <text x="782" y="45" text-anchor="middle" font-family="%s" font-size="11" font-weight="bold" fill="%s">BEASTS SLAIN: %d</text>

  <!-- Boss Name & Lore -->
  <text x="44" y="84" font-family="%s" font-size="27" font-weight="bold" fill="%s">%s</text>
  <text x="44" y="109" font-family="%s" font-size="14" font-style="italic" fill="%s">%s</text>

  <!-- Beveled Health Bar -->
  <rect x="44" y="128" width="812" height="28" rx="5" fill="%s" stroke="%s" stroke-width="1.5"/>
  <rect x="46" y="130" width="%.2f" height="24" rx="4" fill="url(#hp-fill-%s)"/>
  <rect x="46" y="131" width="%.2f" height="7" rx="2" fill="#FFFFFF" opacity="0.14"/>
  <!-- Studs -->
  <polygon points="44,142 38,136 38,148" fill="%s"/>
  <polygon points="856,142 862,136 862,148" fill="%s"/>
  <text x="450" y="147" text-anchor="middle" font-family="%s" font-size="13.5" font-weight="bold" fill="#FFFFFF" stroke="#000000" stroke-width="0.4" paint-order="stroke">%d / %d HP</text>

  <!-- Last Strike Footer -->
  <text x="44" y="186" font-family="%s" font-size="12" fill="%s">%s</text>
</svg>
`,
		html.EscapeString(r.BossName), curHP, maxHP,
		t.Name, t.Surface, t.SurfaceAlt,
		t.Name, t.Crimson, t.CrimsonBright,
		t.Name, t.CrimsonBright, t.GoldDim,
		t.CrimsonBright, t.CrimsonBright,
		monoFont, t.CrimsonBright, r.EncounterNumber, html.EscapeString(strings.ToUpper(r.BossTitle)),
		t.BgTop, t.GoldDim,
		monoFont, t.GoldBright, r.TotalDefeated,
		serifFont, t.Ink, html.EscapeString(r.BossName),
		serifFont, t.InkMuted, html.EscapeString(loreText),
		t.TrackBg, t.Gold,
		innerFillW, t.Name,
		innerFillW,
		t.Gold, t.Gold,
		monoFont, curHP, maxHP,
		monoFont, t.InkMuted, html.EscapeString(footer),
	)
}

// RenderButton renders a 380x50 ornate Gothic plaque action button.
func RenderButton(t Theme, label string, accentCrimson bool) string {
	border := t.Gold
	textFill := t.GoldBright
	inner := t.SurfaceAlt
	if accentCrimson {
		border = t.CrimsonBright
		textFill = t.Ink
		inner = t.Crimson
	}
	escaped := html.EscapeString(label)
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 380 50" width="380" height="50" role="img" aria-label="%s">
  <rect x="2" y="2" width="376" height="46" rx="6" fill="%s" stroke="%s" stroke-width="1.6"/>
  <rect x="6" y="6" width="368" height="38" rx="4" fill="none" stroke="%s" stroke-width="0.8" opacity="0.65"/>
  <polygon points="18,25 23,20 28,25 23,30" fill="%s"/>
  <polygon points="352,25 357,20 362,25 357,30" fill="%s"/>
  <text x="190" y="29" text-anchor="middle" font-family="%s" font-size="12.5" letter-spacing="1.4" font-weight="bold" fill="%s">%s</text>
</svg>
`,
		escaped, inner, border, t.GoldDim, t.GoldBright, t.GoldBright, monoFont, textFill, escaped,
	)
}

func wrapText(text string, maxCols, maxLines int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	var cur strings.Builder
	for _, w := range words {
		if cur.Len() == 0 {
			cur.WriteString(w)
			continue
		}
		if cur.Len()+1+len(w) <= maxCols {
			cur.WriteByte(' ')
			cur.WriteString(w)
		} else {
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(w)
			if maxLines > 0 && len(lines) == maxLines-1 {
				// Put remaining words on the last line and truncate if needed.
				continue
			}
		}
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	if maxLines > 0 && len(lines) > maxLines {
		merged := strings.Join(lines[maxLines-1:], " ")
		lines = append(lines[:maxLines-1], truncateRunes(merged, maxCols))
	}
	return lines
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimSpace(string(r[:max-1])) + "…"
}
