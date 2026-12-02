<h1 align="center">Lathe</h1>
<p align="center">Agent skills, a Go CLI, and a reader for hands-on programming tutorials you work through by hand.</p>
<p align="center">
  <b>Stage:</b> beta · <b>Target:</b> personal fork, published as-is · <b>License:</b> <a href="LICENSE">MIT</a>
  <br>
  <a href="https://github.com/artmsh/lathe/actions/workflows/ci.yml"><img src="https://github.com/artmsh/lathe/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <br>
  <a href="#install">Install</a> · <a href="#usage">Usage</a> · <a href="#comparison">Comparison</a> · <a href="#serving">Serving</a> · <a href="AGENTS.md">Architecture</a> · <a href="https://github.com/devenjarvis/lathe">Upstream</a>
</p>

<p align="center"><img src="docs/img/read-tutorial.png" width="800" alt="A Lathe tutorial with the reading pane on the left and the agent panel docked on the right."></p>

> [!WARNING]
> **Beta.** This fork is built from `main` and publishes no releases or compatibility promise of its own. Flags, metadata fields, and skills can change between commits.

## Rationale

Lathe takes a topic you name and gives you a tutorial to work through in its reader.
This fork adds guides for repositories you already use, tracks when their code excerpts
drift, and supports running the reader behind an authenticating reverse proxy. It also
includes upstream's desktop shell, library shelves, and optional hosted agent.
[Upstream rationale](https://github.com/devenjarvis/lathe#why-does-this-exist)

## Features

- Write and read single- or multi-part tutorials with source links, model attribution,
  a selectable writing voice, and exercise checklists.
- Browse shelves, search by title, topic, tag, repository, or tool version, and recover
  removed tutorials from the Trash.
- Ask questions, verify a tutorial, check your own work for hints, and write the next
  part. Select text in the reader to request an inline correction.
- Create a repository guide with `/lathe-onboard`. Anchored excerpts carry file and line
  references back to a pinned commit. `lathe drift` detects which ones need attention.
- Run the same reader in your browser or in the desktop build. Mermaid diagrams and math
  render using assets bundled with the binary.

## Comparison

Compared with [upstream main at `b486e7e`](https://github.com/devenjarvis/lathe/tree/b486e7e).

| Capability | This fork | Upstream |
|---|---|---|
| Existing-repository guides | `/lathe-onboard`, anchored excerpts, `lathe drift` | — |
| Reverse-proxy serving | `--bind`, `--public-origin`, `--tutorials-dir` | — |
| Inline correction | `/lathe-correct` and the reader's selection popup | — |
| Reader and library | Browser and desktop builds, shelves, Trash, check my work | Browser and desktop builds, shelves, Trash, check my work |
| Agent integration | Hosted agent over ACP, `/lathe-work`, pasteable commands | Hosted agent over ACP, `/lathe-work`, pasteable commands |
| Installation | Go 1.26+ source build or Nix package | Published binaries, Homebrew cask, `install.sh`, `go install` |

## Install

```sh
git clone https://github.com/artmsh/lathe
cd lathe
go build -o lathe   # Go 1.26+, then put ./lathe on your PATH
```

The Nix package and default Go build produce the CLI, which includes the browser reader.
Run `nix-build` against nixpkgs with Go 1.26 or later to get `./result/bin/lathe`.
Use `nix-shell` for the development tools. See [package.nix](package.nix) for using the
derivation with a pinned checkout.

To build the desktop shell from this fork, run `go build -tags desktop,production -o lathe`
and open it with `./lathe app`. The desktop build uses Wails and has platform-specific
dependencies and packaging steps. [Desktop build notes](docs/desktop.md)

Homebrew's `devenjarvis/tap/lathe` cask, `install.sh` in this checkout, and
`go install github.com/devenjarvis/lathe@latest` install upstream releases.

## Usage

Install the embedded skills where your coding agent runs. The default target is Claude
Code. `--agent` also accepts `cursor`, `codex`, `gemini`, `opencode`, `cline`, `windsurf`,
`antigravity`, and `all`. `--user` installs to your home directory for all targets except
Cursor and Windsurf.

```sh
lathe skills install
lathe skills install --agent codex
```

In that agent session, run `/lathe build a digital synth in Zig`. Open the browser
reader with `lathe serve` at `http://localhost:4242`.

<p align="center"><img src="docs/img/library-light.png" width="800" alt="The Lathe library with a sidebar, a Pick up where you left off row, and tutorial covers grouped by shelf."></p>

### Work with an agent

The reader can host an agent you configure on the machine running Lathe via the
[Agent Client Protocol](https://agentclientprotocol.com). Pick an installed ACP agent in
the reader's setup or pass `lathe serve --agent '<command>'`. The coding agent makes model
calls under its own configured login and plan. Lathe supplies the skill instructions and
records results through its CLI or equivalent MCP tools.

Run `/lathe-work` in your existing coding-agent session to connect it to the reader.
For actions supported by more than one path, the reader uses the configured hosted agent,
then the connected worker, then a command you can paste manually. The inline corrector and Ask, Verify, and Extend for repository guides use the
worker or the pasteable command. Repository-guide work needs access to the original
checkout.

| Skill | What it does |
|---|---|
| `/lathe <topic>` | Writes a single- or multi-part tutorial and records its sources, model, and voice |
| `/lathe-onboard [path]` | Writes a guide to an existing repository with code excerpts pinned to `HEAD` |
| `/lathe-verify <slug>` | Follows a tutorial in a scratch directory or reviews an onboarding guide for drift |
| `/lathe-extend <slug>` | Writes the next part |
| `/lathe-ask <slug> <part>` | Answers a question about a part |
| `/lathe-check <slug> <part>` | Checks a scratch copy of your code and gives progressive hints |
| `/lathe-correct <slug> <part>` | Applies a correction you typed against a text selection |
| `/lathe-tag <slug>` | Picks search tags |
| `/lathe-shelf sort\|split <id>` | Proposes library shelf assignments or a split for one shelf |
| `/lathe-voice [name]` | Authors a writing voice |
| `/lathe-work` | Runs a worker that handles jobs from the reader in this session |

Three voices ship built in. `plainspoken` is the default, alongside `companion` and
`principal`. Use Settings › Voices or `lathe voice set-default <name>` to pick a
default.

### Check a guide for drift

`lathe drift <slug>` compares the guide's pinned commit with `HEAD` and classifies
each excerpt as `ok`, `moved`, `renamed`, `changed`, or `broken`. A changed or
broken excerpt marks the guide `stale`. Run `/lathe-verify <slug>` to review the prose
and update its pin. **Check for drift** in the reader runs the Git comparison on the
machine serving the guide and needs a checkout there.

Tutorials live in `~/.lathe/tutorials/<slug>/` as `metadata.json` and one Markdown
file per part. Verification can keep runnable code snapshots as Git tags in the
tutorial's `code/` directory. Reading progress, exercises, workspaces, and check
results live beside the tutorial. By default, shelves, the Trash, and custom
voices live under `~/.lathe/`. [Storage and architecture](AGENTS.md)

## Serving

`lathe serve` listens on loopback by default. Lathe relies on the reverse proxy for
authentication when you widen the bind address. Give access only to people who can act
as the server's user in Lathe. The reader can change the library and, when an ACP agent
is configured, send work to the agent under the server user's account. Lathe checks the origin of state-changing browser requests against the configured
public hostname or the Host forwarded by the proxy.

| Flag | Default | Meaning |
|---|---|---|
| `--port` | `4242` | Listen port |
| `--bind` | `127.0.0.1` | Listen address |
| `--public-origin` | none | Public URL to advertise. Adds its hostname to the browser mutation check and implies `--no-open` |
| `--no-open` | off | Start without opening a browser |
| `--tutorials-dir` | `~/.lathe/tutorials` | Existing library to serve. Overrides `$LATHE_TUTORIALS_DIR` |
| `--agent` | configured agent, if any | Command that runs the hosted ACP agent |

```sh
lathe serve --bind 0.0.0.0 --public-origin https://lathe.example.com --tutorials-dir /srv/tutorials
```

Set `LATHE_TUTORIALS_DIR` to the same existing directory for CLI commands that
should use that library. Hosted agents inherit the server's library path. Local
workers find the server through `~/.lathe/serve.json`. For a worker on another
machine, set the server URL with `lathe work --server`.

Custom libraries keep shelf metadata and proposals in `.lathe-shelves.json`
and `.lathe-shelf-suggestions.json`, and trashed tutorials in `.lathe-trash/`.
Include those paths when syncing the library.

## Scope

Lathe supports personal learning by working through the code yourself. This fork is
published as-is, with issues disabled. [Upstream project](https://github.com/devenjarvis/lathe)

## Limitations

- Verification requires the tutorial's toolchain. A missing tool yields a skipped run.
- Verification in an interactive agent runs with that agent's usual permissions. Hosted
  ACP jobs use a Lathe policy on file and terminal requests the agent sends through ACP.
  The agent's own tools can operate outside that policy, and the scratch directory is
  not an OS sandbox.

## Development

```sh
go test ./...
go vet ./...
mage check   # formatting, vet, lint, race tests, skill parity, and build
```

Edit skills in `.claude/skills/` and regenerate their embedded copies with `mage skills`.
`nix-shell` provides Mage and golangci-lint. [Contributing](CONTRIBUTING.md)
