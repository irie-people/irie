# Proposal: an orchestrator at the front door

Date: 2026-12-08. Status: built on 2026-12-08, as DESIGN §4.25 says, but for the notice's Move button, which waits on a build of the Mac app. The owner asked for a named agent to orchestrate the rest ("oh we need a main orchestration names agent as well to be based on local model and trained and sleep cycled"). Offered a choice between an agent that first only advises and one that routes every request, the owner chose "Route from day one". An agent (Claude Code) wrote this proposal. It builds on [named-agents.md](named-agents.md) and stands in for the issue that AGENTS.md asks for before a sizeable change.

**In short.** An orchestrator is a named agent whose charge is routing. Each new task typed in a task bar goes to it first. It finds the session or named agent that already owns the work, or starts one on the cheapest profile that does the work well, and hands the user's words on unchanged. Its director runs on a local model, so routing costs no tokens. Irie's part is to:

- bring it each new task (the front door);
- let it hand on the user's words by reference, so what arrives is exactly what the user wrote;
- let the user move a request it sent, in one step;
- write each routing down, so the orchestrator's nights learn from where the user sends requests, never from its own picks.

## 1. Why

- **Work that already has an owner gets a new session.** A task typed in a task bar starts a session unless it reads as more for the last jot (DESIGN §4.2). When a session already owns the work, a second one duplicates it, and the two drift apart. Incident command calls the rule "unity of command": each piece of work has one owner.
- **The user does the routing by hand.** Today they find the session that owns the work and type into it. `+auto` picks a profile for a task, but it can't tell that a session already holds the work.
- **The cheap way costs no more effort.** A local model can find the owner, or pick `+local` for a rename, as well as the user can. Over time it can learn the user's own sense of who does what.

## 2. What Irie does

### 2.1 The front door

- **Which agent.** `front = true` on one `[agents.NAME]` entry makes that agent the orchestrator. Its session is kept open like any other: one session, named after the agent.
- **What it gets.** While that session is ready, plain text typed in a task bar goes to it as a message: the core types it as `send` does (§4.7). It also writes the text as the user's words (DESIGN §4.25), with an `id` that step 1 adds to each words line. The bar's notice says it went to the orchestrator.
- **What goes straight on, as now.** Each of these is the user's own routing (§2.4):
  - a task with its own `@` place, `+profile`, model, name, or Send to Top;
  - `:` commands;
  - more for the last jot;
  - a message typed in a session's own composer.
- **Never held up.** The core starts the task as it does today, and the notice says why, when:
  - the orchestrator's session is not open or not ready;
  - the orchestrator has not handed the task on within `front_timeout` (60 s).

  The core then tells the orchestrator where the task went, so it never hands it on a second time. A task is never lost at the front door.

### 2.2 Handing on: `forward`

- **The command.** `irie ctl forward WORDS SESSION|new [+PROFILE] [@REPO] [--space NAME] [--lead SESSION]` takes `WORDS`, the id of the user's words line.
- **The text comes from the record.** The core copies the text exactly from that line; the orchestrator never types it again.
- **Where it goes.** The core sends the text to `SESSION`, as `send` does, or starts a new session with it as the task, as `spawn` does.
- **It stays the user's.** In the target, the text counts as the user's own. A message an agent sends carries `from`, and is left out of the user's words (DESIGN §4.25). `forward` carries no text of the agent's, only the id of words the user typed, so the core writes them as the user's. Text that reaches the orchestrator inside a session's output can't be passed on as the user's.
- **Refused.** `forward` refuses words that did not come through the front door. It refuses words already handed on, and words the user has moved.
- **Its permissions.** What the orchestrator may run without asking is the user's to give, in `allow` under its `[agents.NAME]` in the config (DESIGN §4.25). It never goes in the charge, which the agent can write itself. Without grants a local director asks before anything outside `LocalAllowed` (§6.1), so it would stop at every routing. The grants this proposal suggests:
  - the commands that only read, with any arguments: `Bash(irie ctl list:*)`, `Bash(irie ctl find:*)`, `Bash(irie ctl history:*)` and `Bash(irie ctl conversation:*)`;
  - three commands that also have forms that write, matched whole: `Bash(irie ctl sleep)`, `Bash(irie ctl sleep --json)`, `Bash(irie ctl gabriel)`, `Bash(irie ctl gabriel --json)`, `Bash(irie ctl spaces)` and `Bash(irie ctl spaces --json)`. So `sleep --turn NAME -- COMMAND` never passes as `sleep`;
  - the two that route: `Bash(irie ctl lead:*)` and `Bash(irie ctl forward:*)`.

  Every other form asks first. That includes `sleep --turn`, which runs a command; `gabriel boost`; `route --label`, which teaches the router; and `spaces new`. It also includes `close`, `rest`, `freeze`, `park`, and `send` or `spawn` with text of the agent's own.

### 2.3 Moving a request

- **The notice.** Each request handed on gets a notice: where it went, with the orchestrator's one line on why.
- **Moving it.** The user moves a request in one of three ways:
  - the notice's **Move** button;
  - `:reroute <name|new>` in a task bar while the request's session is selected;
  - `irie ctl reroute WORDS SESSION|new`.
- **What the core does.** It hands the same words on to the new place, as `forward` does. It tells the first session, in Irie's own line, that the user moved the request elsewhere.
- **What a move counts as.** A move is the user's routing (§2.4). Keeping the first pick, or agreeing with it, is not.

### 2.4 Routing, written down

For each request that reaches the front door, and each task the user sends on themselves from a task bar, Irie appends a route line to the orchestrator's `HOME/day/DATE.jsonl`, the file that holds the user's words (DESIGN §4.25):

```json
{"kind": "route", "at": "2026-12-09T14:02:11Z", "by": "owner", "how": "moved", "words": "w-…", "text": "…",
 "roster": [{"id": "s38…", "label": "Fix the Flaky Login Test", "by": "owner"}], "to": "s38…"}
```

- **`by` and `how`.**
  - `owner` with `picked`: the user sent the task on themselves.
  - `owner` with `moved`: the user moved one the orchestrator had sent.
  - The orchestrator's name with `forwarded`: its own pick.
  - A task the core starts because the front door could not take it is written down too, with `by` set to `irie`.
- **`roster`.** The sessions open when the request came, each with its id, its name and who wrote the name:
  - `owner` for a name the user gave, or a first line the user typed;
  - `local:MODEL` for a local model's;
  - the writer otherwise, such as `claude` for Claude Code's title or another agent's spawn task.

  Until Irie keeps who named each session, a name it can't vouch for says `task` or `unknown`, never `owner`.
- **`to`.** The session that took the request, or `new` when one was started for it.
- **What is never written.** Messages typed in a session's own composer: most are conversation, not requests.

## 3. The data rule

The orchestrator's own mind learns to route from the route lines `by: owner`, and from nothing else in them:

- its own picks are written down, so the user can see them and the orchestrator's evals can measure them, but they never teach it: it would learn its own mistakes;
- a roster name that Claude wrote stays out of its training: the night tool shows that session by its id alone;
- the user's words are the request, exactly as typed.

Irie's part is to make sure that `by` is true. Which lines teach, and how, is the night tool's work (named-agents §4).

## 4. What stays out of Irie

- **How it decides.** The orchestrator's charge, memory and evals are in its home, with its training.
- **What it may do.** Its director is a session like any other: Mikael, Gabriel, the permission modes and this repository's clean-room guard all apply. A request the guard would refuse in a session started here, the orchestrator starts in a folder of the user's own.

## 5. Steps

| Step | What | Needs |
|---|---|---|
| 1 | An `id` on each words line; `irie ctl forward` | Named agents 1 and 4, both built |
| 2 | Route lines: `picked`, `forwarded` and Irie's own | 1 |
| 3 | The front door: `front = true`, `front_timeout`, the notice | 1 |
| 4 | Moving: `reroute`, `:reroute`, the notice's Move button, route lines `moved` | 2, 3 |

Each step comes with its tests and is described in DESIGN §4.25. The grants of §2.2 need no step: they are the user's, in the config.

## 6. Open questions

- **Waiting in Ollama's queue.** A local director answers in turn with all other local work, since Ollama answers one request at a time. Should the orchestrator's turns go first, so the front door stays quick?
- **A thumbs-up.** Should the user's thumbs-up on a notice count as their routing? This proposal says no: a habit of agreeing would teach the orchestrator its own picks.
- **Wait or start.** Should the front door wait for the orchestrator at all, or start each task at once and let the orchestrator move it? This proposal waits up to `front_timeout`.
