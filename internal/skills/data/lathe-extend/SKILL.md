---
name: lathe-extend
description: Write the next part of an existing Lathe tutorial, in session. Use when the user invokes /lathe-extend with a slug like "/lathe-extend digital-synth-zig" (the "Add a new part" button in `lathe serve` hands you that command), optionally followed by guidance for where the part should go.
tags: [skill, lathe]
---

# Lathe — Extend a Tutorial

Add the next part to a stored tutorial. Triggered by `/lathe-extend <slug> [guidance…]`. The new part must continue *that* tutorial — its example, its numbers, its voice — not a fresh generic one. Everything about shape, research discipline, and callouts comes from the **`lathe`** skill; read it and apply it. The **voice** is whatever the tutorial was generated in — fetch it from the CLI (see step 1), don't guess or re-pick. This skill only adds what's different about extending: continuity and the `extend-start → write → extend-commit` handshake.

**Lathe MCP tools.** For topic tutorials, if your session has the `lathe_extend_start` and `lathe_extend_commit` tools (`lathe serve` provides Lathe's MCP tools when it hosts you as its agent), use them instead of the `lathe extend-start` / `lathe extend-commit` commands below. `lathe_extend_start` returns the filename on its first line and the full path to write after it; `lathe_extend_commit` takes `part`, `sources` (a list of `{title, url}`) and `model`. Without the tools, run the CLI commands as written.

## Protocol

1. **Absorb the existing tutorial.** Use the directory supplied by the session, if any. Otherwise resolve `<slug>` under `LATHE_TUTORIALS_DIR`, which defaults to `~/.lathe/tutorials`. Keep any override absolute so Lathe commands use the same library after a directory change. Read every part (`part-NN.md`) there. You need the load-bearing context before you write a word:
   - The **controlling example** and the **fixed numbers** (sample rate, page size, buffer size) — reuse them exactly; don't invent new ones.
   - The **controlling metaphor**, if any, and whether a prior part already retired it (if retired, don't resurrect it).
   - The **voice**. Fetch the tutorial's recorded voice and apply it for all tonal choices:
     ```bash
     lathe voice show --tutorial <slug>
     ```
     This prints the wrapped voice spec (guardrail preamble + tone guidance). It resolves the voice recorded on the tutorial's metadata, falling back to the configured default for tutorials stored before voices existed. Don't re-pick or drift the voice; structure and substance still defer to the `lathe` skill, which wins on any conflict with the voice.
   - The **level of the reader**.
   - The **repo and pinned tool versions** in `metadata.json` (`repo`, `repo_branch`, `tools`) — the new part *inherits* them. Write against the same versions; don't silently bump to a newer toolchain. (If the reader explicitly wants to move the tutorial to a new version, that's a heads-up that it may be time for a fresh tutorial, not a quiet drift — flag it rather than re-pinning here.)
   - Where the previous part's **"What's next"** pointed — that's your mandate for this part unless the user's guidance redirects it.
   - The **`kind`**. If it is `"onboarding"`, everything about *shape* comes from the **`lathe-onboard`** skill instead of `lathe` — read it, and see "Extending an onboarding guide" below before you go further.

2. **Research first.** Same discipline as the `lathe` skill's "Research first" step: actually open 3–8 authoritative sources for whatever this new part introduces, take notes with URLs beside the load-bearing facts, and ground or `[!UNVERIFIED]`-flag every load-bearing claim. New material gets the same scrutiny as Part 1 did. No web access? Say so in one line and write conservatively, flagging the load-bearing unknowns.

3. **Reserve the part.** Run:
   ```bash
   lathe extend-start <slug>
   ```
   It prints a single filename (e.g. `part-02.md`) and sets status `extending`. **Capture that exact filename.** If it errors with "already extending or verifying", stop and tell the user — something is mid-flight; don't force it.

4. **Write the part** to the full path returned by `lathe_extend_start`, or to `<printed-filename>` in the tutorial directory from step 1 when using the CLI.
   - **This is the one allowed content write.** The skill writes the part markdown directly into the tutorial dir at the reserved path — that is required and deliberate, because `lathe extend-commit` `os.Stat`s the file there before registering it. (Future reader: don't "fix" this by routing it through a CLI command. There is no such command; the binary owns *metadata*, the skill writes the *part body*.)
   - Follow the full **Tutorial shape** from the `lathe` skill — hook, `## What you'll build`, prerequisites, specific section titles, `## Checkpoint`, `## What's next`, `## Exercises`, `## Sources`. Each part stands alone and ends with a Checkpoint.
   - Because this is **Part N ≥ 2**, open with a `> [!RECALL]` spaced-retrieval beat: one question on a load-bearing concept from a prior part, phrased so the reader must reconstruct the answer (not just recognize it). See the `lathe` skill's recall before/after.
   - For topic tutorials, jigs (```` ```jig <kind> ```` interactive blocks) follow the `lathe` skill's "Jigs — interactive blocks" rules; if you wrote any, run `lathe jig check <reserved-part-path>` and fix what it reports before committing.
   - **One file, this part only.** Don't write `index.md`, don't touch earlier parts, don't write more than one part.

5. **Commit the part.** Run:
   ```bash
   lathe extend-commit <slug> <printed-filename> [--source "<Title>|<url>" …] --model "<model you are running as>"
   ```
   Pass `--source` once for each source you newly consulted for this part, each as *"Title|URL"* (the title becomes the provenance link text) — it folds them into the tutorial's research trail (de-duped). Pass `--model` with the model *you* are running as (e.g. `--model "Claude Opus 4.8"`) so the reading-page byline reflects who wrote the latest part (last-writer-wins; omit it only to leave the existing label untouched). This registers the part, clears the pending marker, and resets status to `unverified`.

6. **Tell the user** it's added: how to view it (`lathe serve`), and that verification is opt-in (`/lathe-verify <slug>` — the "Verify this tutorial" button hands you that command). Then stay in session for follow-ups.

## Extending an onboarding guide (`kind: onboarding`)

Use an interactive session with access to the local repository and run the CLI commands throughout. Apply these rules **before** step 2.

**1. Refuse to extend a drifted guide.** Run the drift check first, from inside the repository:

```bash
lathe drift <slug>          # or: lathe drift <slug> --repo-path <dir>
```

If it reports any `changed` or `broken` anchor — or sets the status to `stale` — **stop and tell the user**: the existing parts no longer describe the code, so a new part written against today's HEAD would sit alongside prose that is already wrong. Ask them to run `/lathe-verify <slug>` first, which re-checks the prose and re-pins the guide. Only then extend.

If drift exits non-zero with "unknown", stop too — you can't confirm the guide's state, so don't add to it.

**2. Inherit the pin. Never re-pin.** The new part quotes the codebase **at `repo_commit`**, not at HEAD. Read the files at that commit:

```bash
git -C <repo> show <repo_commit>:<path>
```

One guide has exactly one pin. `lathe extend-commit` has no `--repo-commit` flag on purpose: a new part written at a newer HEAD alongside older parts pinned at an older commit is precisely the ambiguity this design exists to avoid. Re-pinning belongs to `/lathe-verify` alone, after it has re-confirmed *every* part.

**3. Same anchoring invariant, same reconnaissance.** Every code block is a verbatim anchored excerpt (`path=`/`lines=`) or a command to run — the `lathe-onboard` skill's "hard invariant" applies unchanged. Pick the next subsystem from the previous part's "What's next", the user's guidance, or the hotspot ranking:

```bash
git -C <repo> log --format= --name-only | sort | uniq -c | sort -rn | head -30
```

After `lathe extend-commit`, run `lathe drift <slug>` again and confirm the new part's anchors all come back `ok`.

## Boundaries

- Use `lathe extend-start` and `lathe extend-commit` (or their `lathe_extend_*` MCP tools) for the part's metadata. Use `lathe drift` for an onboarding guide's drift record. Leave `metadata.json` and `drift.json` to Lathe.
- Writing the reserved part-content file into the tutorial dir is the sole content write — and it's required (step 4).
- Don't verify, don't write `index.md`, don't write multiple parts, don't edit existing parts.
- For onboarding guides: **never re-pin** and **never modify the repository** you are documenting.

## Stay in session

You're still their expert guide. Stay available for "make this part harder", "why did we structure it this way", "how'd I do on the checkpoint".
