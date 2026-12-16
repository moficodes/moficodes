# Publishing Your GitHub Profile (`moficodes/moficodes`)

## 1. Create the Special Profile Repository
1. On GitHub, create a **public** repository named **`moficodes`** under your **`moficodes`** account (so its full name is `moficodes/moficodes`).
2. Leave it empty (do not initialize with a README or license on GitHub).

## 2. Push This Directory
From `/Users/mofi/.gemini/antigravity/scratch/moficodes`:

```bash
git add .
git commit -m "feat: forge Gothic astrolabe & living TTRPG profile"
git remote add origin https://github.com/moficodes/moficodes.git
git push -u origin main
```

## 3. Enable Workflow Write Permissions
In your GitHub repository:
1. Go to **Settings → Actions → General**.
2. Under **Workflow permissions**, select **Read and write permissions** and click **Save**.
   *(Required so `Daily Arcane Oracle` and `Tavern Interactions` can commit updated SVGs, `data/state.json`, and `README.md`, and reply to visitor issues.)*

## 4. Smoke-Test End-to-End
1. Open the **Actions** tab → **Daily Arcane Oracle** → **Run workflow** to verify the daily omen updater runs cleanly.
2. Visit `https://github.com/moficodes` and try clicking **Strike the Beast** or **Roll a d20 & Sign the Ledger** to test the live issue-driven interactions!

## Local Preview & Commands
- Re-render all SVGs & `README.md` from `data/state.json`:
  ```bash
  go run ./cmd/chronicle render
  ```
- Simulate a daily oracle roll locally:
  ```bash
  go run ./cmd/chronicle oracle
  ```
- Run the full test suite (including XML validation of all 12 SVGs):
  ```bash
  go test -v ./...
  ```
