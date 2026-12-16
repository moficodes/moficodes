// Command chronicle manages Mofi's GitHub profile state, renders dual-theme
// Gothic high-fantasy SVGs, and updates README.md tables.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/moficodes/moficodes/internal/render"
	"github.com/moficodes/moficodes/internal/state"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "chronicle: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("expected subcommand: render | oracle | ledger | strike")
	}

	sub := args[0]
	fs := flag.NewFlagSet(sub, flag.ContinueOnError)
	statePath := fs.String("state", "data/state.json", "path to state.json")
	assetsDir := fs.String("assets", "assets", "output directory for rendered SVGs")
	readmePath := fs.String("readme", "README.md", "path to README.md")
	replyFile := fs.String("reply-file", "", "optional path to write markdown issue reply")
	authorFlag := fs.String("author", "", "override ISSUE_AUTHOR env var")
	bodyFlag := fs.String("body", "", "override ISSUE_BODY env var")
	noCooldown := fs.Bool("no-cooldown", false, "disable per-user strike cooldown")

	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	s, err := state.Load(*statePath)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	var reply string
	dirty := false

	switch sub {
	case "render":
		// Pure re-render of SVGs and README markers from current state.
	case "oracle":
		roll, err := state.RollD20()
		if err != nil {
			return err
		}
		state.ApplyOracleRoll(s, roll, now)
		dirty = true
	case "ledger":
		author := firstNonEmpty(*authorFlag, os.Getenv("ISSUE_AUTHOR"))
		body := firstNonEmpty(*bodyFlag, os.Getenv("ISSUE_BODY"))
		roll, err := state.RollD20()
		if err != nil {
			return err
		}
		note := state.ParseIssueNote(body)
		_, reply, err = state.ApplyLedgerSign(s, author, note, roll, now)
		if err != nil {
			return err
		}
		dirty = true
	case "strike":
		author := firstNonEmpty(*authorFlag, os.Getenv("ISSUE_AUTHOR"))
		body := firstNonEmpty(*bodyFlag, os.Getenv("ISSUE_BODY"))
		roll, err := state.RollD20()
		if err != nil {
			return err
		}
		cry := state.ParseIssueNote(body)
		var changed bool
		reply, changed, err = state.ApplyBossStrike(s, author, cry, roll, now, !*noCooldown)
		if err != nil {
			return err
		}
		dirty = changed
	default:
		return fmt.Errorf("unknown subcommand %q (expected render, oracle, ledger, strike)", sub)
	}

	if dirty {
		if err := state.Save(*statePath, s); err != nil {
			return err
		}
	}

	if err := render.WriteAllSVGs(*assetsDir, s); err != nil {
		return err
	}
	if err := render.UpdateREADME(*readmePath, s); err != nil {
		return err
	}

	if reply != "" {
		if *replyFile != "" {
			if err := os.WriteFile(*replyFile, []byte(reply+"\n"), 0o644); err != nil {
				return fmt.Errorf("write reply file: %w", err)
			}
		} else {
			fmt.Println(reply)
		}
	}
	return nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
