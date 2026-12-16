# Publishing your GitHub profile (`moficodes/moficodes`)

## Create the special profile repository

1. On GitHub, create a public repository named `moficodes` under your `moficodes` account so its full name is `moficodes/moficodes`.
2. Leave it empty without an initial README or license.

## Push this directory

From `/Users/mofi/.gemini/antigravity/scratch/moficodes`:

```bash
git add .
git commit -m "feat: add Gothic astrolabe and living TTRPG profile"
git remote add origin https://github.com/moficodes/moficodes.git
git push -u origin main
```

## Enable workflow write permissions

1. In your GitHub repository, open `Settings`, then `Actions`, then `General`.
2. Under `Workflow permissions`, select `Read and write permissions` and save.

This permission lets `Daily Arcane Oracle` and `Tavern Interactions` commit updated SVGs, `data/state.json`, and `README.md`, and reply to visitor issues.

## Test the workflows

1. Open the `Actions` tab, select `Daily Arcane Oracle`, and click `Run workflow` to verify the daily omen updater.
2. Visit `https://github.com/moficodes` and click `Roll 1d20 to Strike the Beast` or `Roll a d20 and Sign the Ledger` to test the issue workflows.

## Local commands

Render all SVGs and update `README.md` from `data/state.json`:

```bash
go run ./cmd/chronicle render
```

Simulate a daily oracle roll locally:

```bash
go run ./cmd/chronicle oracle
```

Run the test suite, including XML validation for all 12 SVGs:

```bash
go test -v ./...
```
