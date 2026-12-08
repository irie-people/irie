# Proposal: named agents

Date: 2026-12-08. Status: steps 1 to 5 built the same day, at the owner's word ("Steps 1–5 now"), and described in DESIGN §4.25; step 6 waits on its base model. The owner asked for the first named agent that day ("i want to create a game engineer architect stakeholder agent to be trained on game making and things of that sort, no restrictions to anything really, and i want it to be named and have a sleep cycle"), chose how it thinks ("i want to use opus as a director and builder but the base model be a local one to literally train"), and approved the build. An agent (Claude Code) wrote this proposal. It stands in for the issue that AGENTS.md asks for before a sizeable change.

**In short.** A named agent is the user's own lasting specialist. It has:

- a charge;
- a home that holds its notes and what it has studied;
- a mind of its own: a small local model, trained a little more each night;
- a director: a Claude session that works as the agent by day and hands its own mind what it has earned.

The home and its nights belong to the user and live outside Irie, run by a night tool of the user's own. Irie's part is to:

- know the agent;
- start it under its name;
- give it a turn at night;
- wake it fresh;
- pass its night what only Irie knows: what the user said to it.

## 1. Why

Arch agents (§4.11) are Irie's helpers for every user, and their charges live in this repository. A user's specialist, such as a game engineer or a keeper of ledgers, belongs to that user. Its charge, library, memory and model are personal, so none of them belong here. Today the user can set one up by hand:

- a profile with `args = ["--agent", "NAME"]`, and the charge linked into Claude Code's agents folder;
- a launchd agent that calls `irie ctl sleep --turn NAME -- COMMAND` every half hour (§4.11, "Their sleep").

That leaves three gaps, which only Irie can close.

1. **The user's words.** An agent's own mind may learn only from text Claude did not write. Anthropic's Usage Policy forbids using Claude's outputs to train a model without Anthropic's authorisation (anthropic.com/legal/aup). By day, the user's own words to the agent are the one live source it may learn from. Only Irie can tell those words apart from the rest of a conversation. Messages another agent sent with `irie ctl send`, a task another session wrote, and a playbook all reach the same pane, and all are Claude's text.
2. **The timer.** A night job run from outside Irie needs a launchd agent. Some Macs make that hard: an installer can leave the LaunchAgents folder owned by root. A launchd job also runs outside the privacy permissions the user gave Irie. Irie's core already runs the arch agents' nights, and it can run a named agent's night the same way.
3. **Waking fresh.** A rest keeps a card's conversation, so that waking it resumes the same conversation (§4.3). An agent that has slept should start the day in a new conversation. It should begin from its charge and what the night taught it, not from yesterday's context.

## 2. What a named agent is

The agent's home is a folder that is also a git repository. The home holds the agent's charge, `agent.md`. The charge's frontmatter has an arch agent's keys (`name`, `called`, `nickname`, `icon`, `title`, `description`, `tools` and `color`), and adds these:

| Key | Meaning |
|---|---|
| `director` | The profile that works as the agent by day, such as `claude` |
| `base` | The own mind's base model, as an MLX `REPO@REVISION` or a path. With none, it has no own mind |
| `night_model` | The local model its night works with |
| `sleep` | `on` or `off` |
| `keep` | `auto` keeps any night that does no worse. With `owner`, each night waits for the user |
| `projects` | The folders where it is on call |
| `steak` | Its handle in Stake's record, once Stake's rules allow an agent one |

The config names the home, and the command a night runs. For example:

```toml
[agents.wren]
home = "~/Documents/Agents/Wren"
night = ["~/Documents/Agents/night/bin/night", "run", "--agent", "wren"]
```

The home's layout belongs to the night tool. Irie reads only three things from it:

- the charge;
- `memory/INDEX.md`, the index of what the agent's work has taught it;
- the morning note: the first line of the newest file in `nights/`.

A named agent never takes an arch agent's name, including the names Irie keeps for later, so it can't collide with one that Irie adds.

## 3. What Irie does

### 3.1 Knowing it

- **Reading the charge.** For each `[agents.NAME]` entry, the core reads the charge when it starts, and again when the charge changes.
- **Its profile.** `+NAME` starts a session as the agent. It runs on its director's profile, and gets the charge through Claude Code's `--agents` and `--agent NAME`, the same way the arch agents get theirs (§3.3). So nothing needs linking into Claude Code's own folders. A profile of the same name in the config wins, as it does for the built-in profiles.
- **Environment.** Its sessions carry `IRIE_AGENT=NAME` and `IRIE_AGENT_HOME`, so tools, hooks and the night tool can find it.
- **How it shows.** Its cards show its icon and its called name, as the arch agents' cards do. `irie ctl agents` lists the named agents with each one's last night, the same report as `irie ctl sleep`.

### 3.2 Bedtime and a fresh wake

- **When it is busy.** If one of the agent's sessions is still working when its turn comes, the night job answers "not yet" (exit 75), and the turn comes round again later. Irie never stops an agent mid-task to put it to bed.
- **Before its night.** When its turn comes, Irie rests the agent's idle cards first, so nothing else writes to its home while the night works.
- **After its night.** Its card wakes into a new conversation. The old conversation is kept, as a rest keeps it. The new one's start note holds `memory/INDEX.md` and the morning note, and the charge comes through `--agent`.
- **Cost.** Nothing calls the model until the user, or a task, writes to the agent.

### 3.3 Its night, run by the core

- **Its turn.** A named agent with a `night` command and `sleep: on` gets a turn in the core, as `irie ctl sleep --turn` gives one today:
  - one job runs at a time, in the arch agents' hours;
  - each job runs once a night;
  - exit 75 means "not yet";
  - at the night's end, or when the user comes back, the job gets SIGTERM, then SIGKILL.

  No timer outside Irie is needed.
- **Order.** The arch agents go first, then the named agents, starting with the one whose last night is oldest.

### 3.4 Its own mind by day

**Asking it.** The night trains the own mind on short answers with no system prompt. It keeps a new adapter only if the adapter does better on questions the model never trained on. So by day, the director asks the own mind the same way:

- one question or small task at a time, through the night tool, which answers with the base model and its current adapter;
- the night tool records the director's verdict;
- for a failure, it also records the library sources the night should study.

Irie has no part in this step.

**A session of its own,** `+NAME-own`, comes later.

- **Why not now.** Claude Code reaches a model through the Messages API (§6.1). The MLX server that serves a base model with an adapter answers only OpenAI's endpoints: `/v1/completions`, `/v1/chat/completions` and `/v1/models`, as of mlx-lm 0.32.2.
- **The later design.** Irie's local runtimes would gain `runtime = "mlx"`. Irie starts the MLX server with the adapter in `adapters/current`, and a front in the core translates Messages requests, tool calls and streaming into chat completions.
- **When it pays.** It is worth building once an own mind is big enough to drive Claude Code's tools. A 4-billion-parameter model is unlikely to do that well, with 24k tokens of Claude Code's prompt to read before any work (§6.1).
- **Until then,** `+NAME-own` can be a `command` profile that runs the night tool's chat, as the user's own chat profiles do.
- **Not llama-server.** Converting each adapter to load into llama-server (`--lora`) would avoid the front. But llama-server would then serve a different quantisation from the one the night's gate scored.

### 3.5 The user's words

- **What Irie writes.** For each message the user types or dictates into one of the agent's sessions (in the app, the sidebar or the phone app), Irie appends a line to `HOME/day/DATE.jsonl`:

  ```json
  {"kind": "words", "at": "2026-12-09T14:02:11Z", "session": "s38…", "text": "…"}
  ```
- **What it leaves out:**
  - text another agent sent;
  - spawn tasks that other sessions wrote;
  - playbooks and start notes;
  - pasted text, where the composer can tell it was pasted.
- **What becomes of them.** The night tool decides what to make of the words, and keeping the data rule (§4) is its job.

### 3.6 On call in its projects

A session started in one of the agent's `projects` gets the agent in `--agents`, as every session gets Mikael (§4.11). Its start note also gets a line saying who is on call and what to ask them. Sessions elsewhere never hear of the agent, so their context stays lean.

## 4. The data rule

Nothing Claude wrote may train an own mind or choose its adapter. That rules out:

- the charge, memory, diary and evals;
- the director's tasks;
- anything a Claude session sent.

The own mind trains on three things:

- questions a local model writes from sources whose licence allows training;
- its own passing answers to those questions;
- the user's words.

Irie's part is to make sure that what it writes down as the user's words is theirs alone.

## 5. What stays out of Irie

- **The agent's own things.** The home, the night tool, its training, its library and its evals belong to the user, on the user's computer.
- **Steak.** An agent's commits carry an `Agent: NAME` trailer. What that work earns is for Stake's rules to decide, and those rules change only in Stake's own repository.
- **Freedom and guards.** A named agent's sessions are like any other sessions. Mikael, Gabriel, Raffi, the permission modes and this repository's clean-room guard all apply to them.

## 6. Steps

| Step | What | Needs |
|---|---|---|
| 1 | `[agents.NAME]`, `+NAME`, `IRIE_AGENT`, its icon on its cards, `irie ctl agents` | |
| 2 | Its night, run by the core in its turn | 1 |
| 3 | Bedtime: its idle cards rested before its night, and a fresh wake after | 2 |
| 4 | The user's words, written to `day/DATE.jsonl` | 1 |
| 5 | On call in its projects | 1 |
| 6 | `runtime = "mlx"`, and `+NAME-own` as a session | A base model that can drive tools |

Each step comes with its tests, and is described in a new section of DESIGN, next to §4.11.

As built, steps 1 to 5 differ from §3 in one way. What a named agent may do without asking is `allow` in its `[agents.NAME]` table, joined to its sessions' `permissions.allow`, rather than a line of its charge: the agent writes its own home, so a grant there would be one it gives itself.

For step 6: a Qwen3 base served by `mlx_lm.server` needs `--chat-template-args '{"enable_thinking": false}'`, or its adapter writes tool tokens before its answer.

## 7. Open questions

- If the user hasn't yet reviewed a night (`keep: owner`), should the agent still wake fresh after it?
- Should named agents appear in the Arch Agents tab, or in a tab of their own?
- Should Irie write every message the user sends to the agent, or only the ones that teach it something, such as a correction or a preference? This proposal writes every message, and lets the night tool sort them.
