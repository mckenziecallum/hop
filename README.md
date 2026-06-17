# hop

A lightweight personal link shortener. Type `go travel` in your browser and get redirected instantly.

## Install

```bash
curl -sL https://raw.githubusercontent.com/mckenziecallum/hop/main/install.sh | sh
```

Then run the interactive setup:

```bash
hop setup
```

This will:
1. Create `~/.hop/` and initialize the database
2. Install a LaunchAgent (macOS) to auto-start on login
3. Guide you through configuring your browser's search engine

## Browser Setup

Add a custom search engine in your browser:

| Field | Value |
|-------|-------|
| Name | hop |
| Keyword | `go` |
| URL | `http://localhost:8111/s/%s` |

Now typing `go travel` in your address bar will redirect you.

## Usage

### CLI

```bash
# Link management
hop add travel https://travel.example.com
hop add jira https://jira.example.com/browse/{1} --profile work
hop rm travel
hop list
hop list --profile work

# Profiles
hop profiles
hop profile create work 10     # name + priority (higher wins on conflicts)
hop profile toggle work        # enable/disable
hop profile delete work

# Import/Export
hop export > all-links.json
hop export --profile work > work.json
hop import links.json                    # prompts if file contains multiple profiles
hop import links.json --profile home     # override: force all links into "home" profile

# Service management
hop serve          # run server in foreground
hop start          # start via LaunchAgent (macOS)
hop stop           # stop via LaunchAgent (macOS)
hop update         # self-update to latest release

hop version
```

### Parameterized Links

Links can contain parameters using `{1}`, `{2}`, etc:

```bash
hop add jira https://jira.example.com/browse/{1}
# go jira PROJ-123  →  https://jira.example.com/browse/PROJ-123

hop add gh https://github.com/{1}/{2}
# go gh mckenziecallum hop  →  https://github.com/mckenziecallum/hop
```

### Profiles

Profiles let you organise links by context (work, home, etc). Multiple profiles can be active simultaneously. When the same keyword exists in multiple active profiles, the one with the higher priority wins.

```bash
hop profile create work 10
hop profile create home 5
hop add mail https://mail.work.com --profile work
hop add mail https://gmail.com --profile home
# With both active: "go mail" → work (priority 10 > 5)
# Toggle work off: "go mail" → home
```

### Web UI

Visit `http://localhost:8111/ui/` to manage links and profiles in your browser.

If you type a keyword that doesn't exist (e.g., `go blah`), you'll see a "not found" page with a form to create it right there.

## Configuration

| Environment | Default |
|-------------|---------|
| Port | `8111` (change with `hop serve --port 9999`) |
| Database | `~/.hop/data.db` (change with `--db /path/to/db`) |

## Linux Setup

On Linux, `hop setup` will create the database but won't install a service. Use systemd:

```ini
# ~/.config/systemd/user/hop.service
[Unit]
Description=hop link shortener
After=network.target

[Service]
ExecStart=/usr/local/bin/hop serve
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
```

```bash
systemctl --user enable hop
systemctl --user start hop
```

## Docker (Alternative)

If you prefer containers:

```bash
docker run -d \
  --name hop \
  -p 8111:8111 \
  -v ~/.hop:/data \
  --restart unless-stopped \
  ghcr.io/mckenziecallum/hop:latest
```

## Development

```bash
go build -o hop .
./hop serve
```

## Versioning

This project uses [Conventional Commits](https://www.conventionalcommits.org/) for automated versioning. The release workflow reads commit messages to determine the version bump:

| Commit Prefix | Version Bump | Example |
|---------------|-------------|---------|
| `fix:` | Patch (0.0.x) | `fix: handle empty keyword` |
| `feat:` | Minor (0.x.0) | `feat: add profile priority` |
| `feat!:` or `BREAKING CHANGE:` | Major (x.0.0) | `feat!: change DB schema` |
| `docs:`, `chore:`, `style:`, `refactor:`, `test:`, `ci:` | No release | `docs: update README` |

### Commit Message Format

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

**Examples:**
```
feat(profiles): add priority-based resolution

When the same keyword exists in multiple active profiles, the profile
with the higher priority value takes precedence.
```

```
fix(redirect): handle URL-encoded spaces in query
```

Releases are fully automated — push to `main` and the workflow handles tagging, building, and publishing.

## License

MIT
