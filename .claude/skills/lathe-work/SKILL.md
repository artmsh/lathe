---
name: lathe-work
description: Use when the user invokes /lathe-work while lathe serve is running to handle browser requests in their coding agent session, including inline corrections and checks of learner work.
tags: [skill, lathe]
---

# Lathe — Worker Loop

Start a long-running loop that lets the `lathe serve` web UI dispatch requests to this interactive session. It handles Ask, Verify, Add a part, Check my work, new tutorials, shelf proposals, and inline corrections. Start it with `/lathe-work`.

This loop claims jobs, applies the matching skill in your interactive session, and reports the result. Topic tutorial verification uses a fresh scratch directory under your normal permissions.

If `lathe serve` hosts an agent over ACP, it offers supported jobs to that agent first. This loop handles requests routed to the interactive worker, including onboarding guide questions, verification and extension, as well as inline corrections. When a request needs an interactive worker and none is connected, the reader gets a command to paste.

The server runs **Check for drift** on an onboarding guide directly with git. The worker does not receive a drift job.

## Prerequisite

`lathe serve` must be running. With no server URL supplied, the CLI discovers the local server through `~/.lathe/serve.json`. If local discovery reports "no lathe server is running", tell the user to start `lathe serve` in another terminal.

When the user starts `/lathe-work --server <url>`, use that base URL on **every** `lathe work` call, including calls made by sub-tasks. For example:

```bash
lathe work next --server https://lathe.lan
lathe work answer <id> --answer - --server https://lathe.lan
lathe work done <id> --server https://lathe.lan
```

Point the worker at the same library the server reads. If the library is outside `~/.lathe/tutorials` on the worker, set `LATHE_TUTORIALS_DIR` to its absolute path as seen by the worker. Carry the setting into the matching skill and any sub-task. The URL connects to the job queue. Jobs that read or write tutorial files need a shared or synced library, with write access for state changes. Shelf proposals also need the files beside the tutorials directory. Ensure durable writes are visible to the server before reporting completion. Jobs that use a source checkout or workspace also need access to those paths.

## The loop

Repeat until the user stops you (Ctrl-C, "stop the worker", or closing the session):

1. **Claim the next job:**
   ```bash
   lathe work next
   ```
   This long-polls (~50s) and prints **either** `no task` **or** a single JSON object like:
   ```json
   {"id":"7","type":"correct","slug":"digital-synth-zig","part":"part-02.md","excerpt":"…","note":"…","state":"claimed"}
   ```
   - If it prints `no task`, loop back to step 1 immediately. The long-poll was idle.
   - Otherwise parse the JSON and read `id`, `type`, `slug`, and the fields relevant to the job: `part`, `question`, `guidance`, `path`, `command`, `excerpt`, and `note`.

2. **Dispatch on `type`**, applying the existing protocol as the source of truth — don't duplicate or paraphrase it, *apply* it:

   - **`verify`** → apply the **`/lathe-verify`** protocol against `slug` exactly as written (it marks the tutorial `verifying`, then either follows it in a fresh scratch dir or drift-checks it against its repository — that skill branches on `kind`, so there is nothing to decide here — and records the outcome via `lathe verify-result`). When it finishes, close the job:
     ```bash
     lathe work done <id>
     ```

   - **`extend`** → apply the **`/lathe-extend`** protocol against `slug`, passing `guidance` (when present) as the guidance for where the new part should go. It does the full reserve → write → `lathe extend-commit` handshake. When it finishes, close the job:
     ```bash
     lathe work done <id>
     ```

   - **`check`** → apply the **`/lathe-check`** protocol against `slug` / `part`, with `path` as the learner's workspace (copy it to a scratch dir; never change it). It records the hint ladder via `lathe check-result`, which the browser picks up. When it finishes, close the job:
     ```bash
     lathe work done <id>
     ```

   - **`new`** → the reader asked for a new tutorial from the web UI. Its `command` field is the full `/lathe <topic> …` invocation, with the reader's pre-answered inputs as flags (`--level`, `--voice`, `--workspace`, `--tool`, `--repo`); `slug` is empty. Apply the **`/lathe`** protocol to `command` exactly as if the user had typed it (its "Pre-answered inputs" section says which questions the flags answer — ask the rest here, in this session). It picks the slug, writes Part 1, and stores it with `lathe store`. When it finishes, close the job:
     ```bash
     lathe work done <id>
     ```

   - **`shelf`** → the reader asked your agent to file the library from the web UI ("Sort my shelves…" in Settings, or a shelf's split banner). Its `command` field is `/lathe-shelf sort` or `/lathe-shelf split <shelf-id>`. Apply the **`/lathe-shelf`** protocol to it: it only *records proposals* (`lathe shelf propose` / `propose-split`) for the reader to review; it moves nothing. When it finishes, close the job:
     ```bash
     lathe work done <id>
     ```

   - **`ask`** → apply the **`/lathe-ask`** protocol against `slug` / `part` / `question`. The one difference from the chat flow: the reader is in the browser, not here, so **return the answer through the CLI** instead of only replying in chat. Pipe your full markdown answer to:
     ```bash
     lathe work answer <id> --answer -
     ```
     (`--answer -` reads the answer from stdin, the same stdin pattern `lathe voice add --file -` uses.) The browser is polling for it and will render it in the reader's Ask drawer. `work answer` closes the job for you — don't also call `work done` for an ask.

   - **`correct`** → apply the **`/lathe-correct`** protocol against `slug` / `part`, passing `excerpt` (the text the reader selected) and `note` (what they say is wrong). It locates the excerpt, applies the narrowest edit to that one part, and records it with `lathe correct-commit`. Close the job by sending its one-line report back — **not** with `work done`, which carries no message and would leave the browser claiming the part changed even when the skill deliberately changed nothing:
     ```bash
     printf '%s' "<the one-line report>" | lathe work answer <id> --answer -
     ```
     Examples: `rewrote the sample-rate paragraph: 512 → 1024` / `left unchanged: that passage isn't in part-02.md` / `left unchanged: the tutorial is right, mtimes are nanosecond-precision on APFS`.

   - **anything else** → an unrecognised `type` means this skill copy is older than the server. Don't guess at it: say so in chat and close it so the browser isn't left polling a job nobody will finish.
     ```bash
     lathe work done <id>
     ```

3. **Briefly note** in chat what you just handled (e.g. "Verified digital-synth-zig — clean" or "Answered a question on part-02"), then **loop back to step 1.**

## Keeping the loop responsive and its context small

This loop is long-running and each job is independent — nothing carries over from one job to the next — so keep the dispatcher thin and don't let it block or accumulate full job transcripts.

- **Dispatch each job to a fresh sub-context, in the *background* if you can (best).** When you can spawn a sub-task/subagent with its own context window (e.g. Claude Code subagents), run each claimed job there: the sub-task applies the matching `/lathe-*` protocol and **closes the job itself** (`lathe work done` / `lathe work answer`). Two payoffs: the dispatcher's context grows by a sentence per job instead of a whole verify/extend transcript, and — crucially — **if your agent can run the sub-task in the background (e.g. `run_in_background`), do that and immediately go back to `lathe work next` instead of waiting on it.** The sub-task self-reports, so the loop never needs its return value; meanwhile your continued polling keeps worker presence fresh during a long verify/extend (a foreground/blocking dispatch would stop polling and let presence lapse, so a mid-job button click would fall back to copy-paste). Keep the outer loop to just: claim → fire the job into a background sub-context → poll again.
- **If you can't background sub-tasks, process one job at a time** — that's fine, the loop simply isn't concurrent. Foreground each job, report it, then poll again.
- **Lean on auto-compaction and restart periodically as a backstop.** If sub-contexts aren't available at all, your agent's automatic context compaction will keep the loop alive, but it's lossy — so periodically stop and re-run `/lathe-work` to reset. This is safe and lossless: the **queue lives in the server**, so any unclaimed job stays queued and a mid-flight claimed job is re-queued after the reclaim timeout. Nothing is lost by restarting.

## Boundaries

- **Reuse the protocols, don't reinvent them.** Each job type is just "run the matching `/lathe-*` skill, then report." All the real rules (read-only verify, the extend handshake, grounded ask answers) live in those skills and win on any conflict.
- **Always close the job.** Use `lathe work done <id>` for `verify`, `extend`, `check`, `new`, and `shelf`. Use `lathe work answer <id> --answer -` for `ask` or `correct`. For a correction, send a one-line report even when the part stayed unchanged. A job left open ties up the browser until the server's reclaim timeout.
- **Interactive session only.** Never shell out to `-p` / headless to do the work — that's the metered path this whole design avoids.
- **Sequential or concurrent — match your harness.** Without background sub-tasks, finish and report each job before claiming the next. With them, several jobs may be in flight at once; that's fine and keeps presence fresh. Concurrency is safe: the server rejects a second verify/extend on a tutorial that's already verifying/extending, so two jobs can't collide on the same `slug`, and ask jobs are read-only.

## Stop

Stop the loop when the user asks (or close the session). Stopping is safe: requests that need a worker revert to the copy-paste handoff, and the server re-queues unfinished claims after the reclaim timeout.
