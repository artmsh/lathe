---
name: lathe-verify
description: Verify that a stored Lathe tutorial actually works — by following a topic tutorial end to end in a fresh scratch dir, or by drift-checking an onboarding guide against its repository. Use when the user invokes /lathe-verify with a slug like "/lathe-verify digital-synth-zig" (the "Verify this tutorial" button in `lathe serve` hands you that command).
tags: [skill, lathe]
---

# Lathe — Verify a Tutorial

Check that a stored guide is still true, and record the outcome. Triggered by `/lathe-verify <slug>`. What "still true" means depends on the kind of guide:

- A **topic tutorial** is verified by following it exactly as a reader would, in a throwaway directory. For interactive runs, use a fresh `mktemp -d` under the user's normal permissions.
- An **onboarding guide** describes a codebase you cannot recreate, so verification checks whether the guide still describes the code.

This skill is **read-only with respect to the tutorial**: never edit the parts or the metadata. Record the result through Lathe. For a topic tutorial, Lathe can also save the reconstructed code as a per-part git history (the **code snapshot**) so the reader can check out or diff the code at any passing part afterwards.

**Lathe MCP tools.** For topic tutorials, if your session has the `lathe_verify_result` tool (`lathe serve` provides Lathe's MCP tools when it hosts you as its agent), record every status with it instead of running `lathe verify-result`. The flags map one-to-one onto its arguments: `--status` → `status`, `--part` → `part`, `--failed-step` → `failed_step`, `--error` → `error`, `--code` → `code` (an absolute path); the session's slug is the default. Without the tool, run the CLI commands below as written.

**Hosted by `lathe serve`.** When `lathe serve --agent` runs you for a topic tutorial's Verify button, use the scratch directory named in the prompt as `$SCRATCH` in step 2. Run commands there, and record your result before Lathe removes the directory. Verify an onboarding guide in an interactive session with access to its local repository.

**Opt-out:** if the user invoked `/lathe-verify <slug> --no-save`, skip every snapshot step below (no `git init`, no commits or tags, no `--code`). Everything else is unchanged.

## First: which kind of guide is this?

Use the tutorial directory supplied by the session, if any. Otherwise resolve `<slug>` under `LATHE_TUTORIALS_DIR`, which defaults to `~/.lathe/tutorials`. Keep any override absolute so Lathe commands use the same library after a directory change. Read that directory's `metadata.json` and check `kind` before anything else.

- **`"onboarding"`** → this is a guide to an existing codebase. There is nothing to build in a scratch dir; you cannot recreate someone's repository. Use the **Onboarding protocol** below.
- **Anything else** (including a missing `kind`, which every pre-feature tutorial has) → a topic tutorial. Use the **Tutorial protocol** below.

## Tutorial protocol

1. **Mark it in-flight first:**
   ```bash
   lathe verify-result <slug> --status verifying
   ```
   This sets the spinner badge in the web UI. If it errors with "cannot verify while it is extending", stop — a part is mid-flight; don't verify on top of it.

2. **Make a fresh scratch dir and work there:**
   ```bash
   cd "$(mktemp -d)" && SCRATCH="$PWD"
   ```
   Everything the tutorial tells the reader to create happens here, not in the user's project. (Status is set by *this skill*, never by the web/CLI button — so an unclicked button can never strand a tutorial at `verifying`.)

   Then start the snapshot repo at the scratch root, ignoring dependency and build-output dirs so only source is kept:
   ```bash
   git init --quiet
   printf '%s\n' node_modules/ target/ .zig-cache/ zig-cache/ zig-out/ __pycache__/ .venv/ venv/ .gradle/ .DS_Store > .git/info/exclude
   ```
   Add any other dependency/build-output dir the tutorial's toolchain produces to `.git/info/exclude` as you meet it. (Use `.git/info/exclude`, not a `.gitignore`, so the snapshot never contains a file the tutorial didn't ask for.)

3. **Follow each part in order.** Read the tutorial's `part-NN.md` files from `part-01` up. Install the prerequisites, create the files and paste the code blocks exactly as written, in order, then run the `## Checkpoint` command and compare against the stated expected output.
   - **Skip the pedagogical and provenance callouts** — `> [!PREDICT]`, `> [!RECALL]`, and `> [!UNVERIFIED]` are not verifiable steps. They prompt the reader or flag uncertainty; there's nothing to execute.
   - **Don't execute ```` ```jig ```` blocks** — they are interactive reader aids, not steps. But a jig can assert a fact (a Guess first answer key, an expected value): if your run contradicts one, report it as a failure the same way you'd report wrong prose.
   - Treat the Checkpoint commands and code blocks as the executable surface.
   - **Reader exercises** ("Now you write one" and similar) still have to be written for later checkpoints to pass. Write a minimal, correct solution so the snapshot is the complete, runnable code at that part.
   - **After a part's checkpoint passes, snapshot it** (from `$SCRATCH`, tag = the part's filename without `.md`):
     ```bash
     git -C "$SCRATCH" add -A
     git -C "$SCRATCH" -c user.name=lathe -c user.email=lathe@localhost commit --quiet --allow-empty -m "part-NN: <part title>"
     git -C "$SCRATCH" tag part-NN
     ```
     Do this only for parts that pass, so every tag marks code that worked. If the tutorial itself runs `git init` at the scratch root (it manages its own repo there), don't fight it: skip the snapshot for this run and tell the user why.

4. **Record the terminal result** with the matching command:
   Pass `--code "$SCRATCH"` with `verified` and `failed` (when at least one part was tagged) so Lathe saves the snapshot into the tutorial. Leave it off for `skipped`, for `--no-save`, and when no part was tagged.
   - **Everything works** → `lathe verify-result <slug> --status verified --code "$SCRATCH"`
   - **A required tool isn't installed** → `lathe verify-result <slug> --status skipped`
     This is **not a failure** — it's the ⚠️ Skipped badge, meaning "couldn't run it here," not "the tutorial is wrong." Use it whenever the toolchain the tutorial needs (compiler, runtime, SDK) is missing locally.
   - **Something genuinely breaks** (wrong output, code doesn't compile, a step contradicts itself) →
     ```bash
     lathe verify-result <slug> --status failed \
       --part <part-NN.md> \
       --failed-step <1-indexed step number within that part> \
       --error "<the error message or mismatched output>" \
       --code "$SCRATCH"
     ```
     The snapshot then holds the parts that passed, up to the one before the failure.
   - If `verify-result` reports that the status was recorded but the snapshot couldn't be saved, the result still stands; tell the user why the code wasn't kept.

5. **Report to the user** what happened — verified clean, skipped (and which tool was missing), or where exactly it failed — and, when a snapshot was saved, which parts it covers (e.g. `git -C "$tutorial_dir/code" diff part-03 part-04`, with `tutorial_dir` set to the tutorial's absolute path).

## Onboarding protocol (`kind: onboarding`)

For an onboarding guide, "does it still work" means "does it still describe the code". **Do not `mktemp -d`, do not build anything, do not try to reconstruct the repo.** The binary computes drift with git. Use the CLI throughout this protocol to inspect drift and record the result, including a new pin when the prose still holds.

1. **Mark it in-flight:**
   ```bash
   lathe verify-result <slug> --status verifying
   ```
   Same conflict guard as above: if it errors because the guide is extending, stop.

2. **Run the drift check.** From inside the repository if you can (that is the resolution path that always works), else pass the path:
   ```bash
   lathe drift <slug>          # or: lathe drift <slug> --repo-path <dir>
   ```
   - It exits **non-zero with "unknown"** when the pinned commit isn't in the repo — a shallow clone, a rebased branch, a fresh clone that GC'd it. That is not a failure of the guide. Record `--status skipped` with an `--error` naming the reason, tell the user which checkout to run it from, and stop.
   - `moved` and `renamed` anchors are **not drift**. The guide still describes the code; only line numbers or paths shifted. Note them in your report and move on.
   - `changed` and `broken` anchors are what you actually judge.

3. **Judge the prose against the changed regions.** For each `changed` or `broken` anchor, open the file at HEAD (`lathe drift <slug> --json` gives you the current line numbers) and read what the code does *now*. Then read the paragraphs around that excerpt in the part. Ask one question: **does the surrounding prose still tell the truth?**
   - A renamed local variable, a reformatted signature, an added comment — the excerpt is stale but the explanation still holds. That is a **pass**.
   - A changed control flow, a removed branch the prose walks through, a deleted file the guide sends the reader to — the explanation is now wrong. That is a **failure**.

4. **Record the terminal result:**
   - **The guide still describes the code** →
     ```bash
     lathe verify-result <slug> --status verified --repo-commit "$(git -C <repo> rev-parse HEAD)"
     ```
     `--repo-commit` **re-pins the guide to HEAD**, so the next drift check measures from here. This command and `lathe store` are the only two places a guide is ever re-pinned. Pass it only when you actually confirmed the prose at HEAD — re-pinning a guide you didn't check erases real drift.
   - **The prose is now wrong somewhere** →
     ```bash
     lathe verify-result <slug> --status failed \
       --part <part-NN.md> \
       --error "<which anchor, and what the code does now that the prose says it doesn't>"
     ```
     **Do not re-pin a failed verify** — leave the pin where it is so the drift record stays meaningful.
   - **The pin is unreachable** → `--status skipped` with an `--error` explaining which repo/commit was missing.

5. **Report to the user**: the counts (`3 ok, 2 moved, 1 changed`), what you judged about the changed regions, and whether you re-pinned.

## Boundaries

- **Read-only on the tutorial.** Use `lathe verify-result` or `lathe_verify_result` to record results and snapshots. Use `lathe drift` for drift records. Leave the parts, `metadata.json`, `verify-result.json`, `drift.json`, and stored `code/` snapshot to Lathe.
- **Read-only on the repository.** When verifying an onboarding guide, keep the working tree and Git refs as you found them.
- **Scratch isolation.** For an interactive topic verification, use the fresh scratch directory under the user's normal permissions. For a hosted verification, follow the session's scratch-directory policy.
- **Skipped ≠ failed.** A missing toolchain — or an unreachable pinned commit — is `skipped`. Reserve `failed` for the guide being genuinely wrong.
- **`--repo-commit` only on a confirming verify.** Never re-pin alongside `failed` or `skipped`.
- Status is always set by this skill, never by the handoff button.
