# Irie for iPhone

Date: 2026-10-31; the native app 2026-11-01. Status: first build. Read with [DESIGN.md](DESIGN.md) and [CORE.md](CORE.md).

Irie for iPhone runs Irie from your phone: every session on each of your machines, red when one needs you, its conversation, a message box, buttons for what it asks, and a task bar that starts work on any machine. It is a web app that you add to the Home Screen, served by Irie itself on each machine over your own network, and a native app of the same shape for whoever builds it in Xcode (§4.1). The core still runs every agent on its machine, so nothing stops when the phone sleeps or leaves.

## 1. Why a web app

A native iPhone app needs a current Xcode to install, and without a paid developer account Apple lets a sideloaded build run seven days. A web app on the Home Screen has its own icon and full screen, runs on any recent iOS, takes updates the moment a machine has them, and needs no account. So the web app is the one every phone can have; the native app (§4.1) talks to the same gateways for those who sign it themselves.

## 2. How it works

```mermaid
flowchart LR
  phone(["iPhone: the Irie web app"])
  subgraph mac["each machine"]
    gw["irie remote serve: HTTPS gateway"]
    core["irie core"]
  end
  phone -- "HTTPS on the local network: /api/call, /api/subscribe" --> gw
  gw -- "unix socket, NDJSON" --> core
```

- **The gateway** is `irie remote serve`, a client of the core's socket like the Mac app (CORE.md §2). It keeps no rules: it relays an op and its reply as the core wrote them, and a subscription's frames as they come. It serves the app's files from the binary (`internal/remote/web`), so every install brings the phone the new app. The core runs it in its own window, `irie-agents:irie-remote`, under the supervisor that restarts the core, while `remote.on` is set, and starts it again after an install or a change of its settings (`internal/core/remote.go`). Restarting it touches no agent (DESIGN §2.1, principle 6).
- **Only a phone's ops** pass (`remote.Ops`): `hello`, `list`, `input`, `complete`, `conversation`, `send`, `park`, `unpark`, `close`, `reopen`, `undo`, `redo`, `rename`, `priority`, `freeze`, `thaw`, `rate`, `result`, `route`, `dog`, `reorder`, `screen`, `keys` and `zen`. What acts on the machine's own screen (`show`, `flip`), on Irie's setup (`config`, `theme`, `tool`, `local`, `preflight`, `move`, `trod`) or only agents send (`hook`, `status`) is refused with `unknown_op`, and `hello` names only the features a phone may use. A subscription takes only `session`, `agent`, `conversation` and `screen`. The gateway leaves out the rows of the core's peers, the other machines' sessions it shows in its own list (DESIGN §2.8): a phone pairs with each machine itself, and a core paired through this gateway hears only this machine's sessions.
- **Two ops for a client without a terminal** (DESIGN §2.4): `screen` reads what a session's terminal shows, as plain text, and while it waits on you the numbered choices of the prompt at its bottom, as Claude Code draws a permission, a question or a plan (`1. Yes`, `2. Yes, and don't ask again…`). `keys` presses keys there: a digit or letter, or Enter, Escape, the arrows, Tab and the like, never Ctrl+C, and types text without Enter. So a phone answers a prompt with the key a person would press. Both go through the core, the only writer to tmux, and `keys` takes its turn with `send`.
- **The terminal, live** (DESIGN §2.4): a subscription to one session with `screen: true` streams what its terminal shows, as the app's Term view draws it (§4). Its first `screen` frame has every line, as `capture-pane -e` writes it, with the SGR escapes of its colours and the spaces a line was written with; the next ones have only the lines that changed, and the size, the cursor and a prompt's choices each time. While someone watches, the core reads the terminal four times a second, one read at a time, and at once after a key or a message, and sends a frame only when the screen changed; when the last one stops watching, it stops reading (`internal/core/screenfeed.go`). `hello` names it `screen-live`. Nothing changes the terminal's size for the phone: an agent never sees who watches it.

### 2.1 The API

The HTTPS port (`remote.port`, 7387) serves the app and its API; the port below it serves only the setup page, over plain HTTP.

| Call | What |
|---|---|
| `GET /api/info` | The machine's id, name, version, API and OS. No token |
| `POST /api/pair` `{code, device}` | A paired phone's token, and the machine. A wrong code is `bad_code`, an expired or used one `expired`, the fifth wrong one `too_many` |
| `POST /api/call` `{op, args}` | The core's reply: `{ok, result}` or `{ok:false, error}`, with the core's own words. A machine whose core restarts says `core_down` |
| `POST /api/subscribe` args | A stream of NDJSON: `{ok}` first, then the core's frames (DESIGN §2.4), and `{"t":"ping"}` every 15 s. The args are `session`, `agent`, `conversation` and `screen` |
| `DELETE /api/device` | This phone forgets itself on the machine |
| `POST /api/push` `{subscription, vapid, done}` | Notifications to this phone: its `PushSubscription`, the key it subscribed with, and whether a finished turn is news too. A first notification goes out at once, so the phone knows they work; a push service that can't be reached is `push_failed` |
| `DELETE /api/push` | No more notifications to this phone |

Every call but `info` and `pair` takes `Authorization: Bearer <token>`; an unknown token is 401 `unpaired`. The app on one machine talks to every other machine's gateway, so the API lets a page from any local name or address ask (CORS), and no page on the internet; a token, never a cookie, says who calls. Every POST must say `Content-Type: application/json`, which no page can send to another origin without asking first, so no page elsewhere can spend a pairing code's tries. The setup port serves only the setup page, its script, its icons and the profile.

### 2.2 Panes on the phone

A web pane of the plugins folder (DESIGN §4.17), a web app of yours on this machine, can be on the phone too, at a port of its own. Name it in config.toml by its id, its plugin's name, a dot and the pane's:

```toml
[remote.panes]
"invoices.invoices" = 7390
```

The gateway then serves `https://<this machine>.local:7390/`, and the same port at each of the machine's addresses, over HTTPS with the app's certificates (§3), and passes each request on to the app at the pane's address. So an app that listens only on 127.0.0.1 goes on the phone's Home Screen: open its address in Safari on the phone, then Share › Add to Home Screen. `irie remote panes` prints each address. Nothing in the app changes; macOS asks no firewall question for it, since the gateway is what listens; and nothing goes over the network unencrypted.

- **The core says which panes are on**, as for the Mac app's tabs: the gateway asks with the `plugins` op and goes by the answer for 15 s, or for a minute while the core doesn't answer, as during an install. A pane that is off, gone, off this machine (`remote = true`) or a view of the Mac app's own gets a page that says so, and nothing reaches the app. When the app itself doesn't answer, the page says that.
- **Each request reaches the app as from one of its own pages** on this machine. The Host header is the pane's address. An Origin or a Referer of the address the phone sees becomes the app's, so the app's own check that a form came from its own pages holds, and a form from any other site still fails it. A redirect to the app's own address comes back as the phone's. The phone's own X-Forwarded headers are dropped, and the gateway's say who asked, by which name, over HTTPS. The gateway adds nothing to the app's answers and keeps none of its cookies.
- **Only the local network**, as for the app, and **only a pane on this machine**: its origin must be 127.0.0.1, ::1 or localhost, so `remote.panes` can't make the gateway reach another machine.
- **What to put there.** Every request reaches the app from this machine, so name only an app with a login of its own: an app that trusts whatever comes from 127.0.0.1 would trust the whole local network. The panes share the machine's name, and a cookie keeps to a name, not a port (RFC 6265 §8.5), so a cookie one pane's app sets goes to the others too. They are already your apps, on your account, so that gives none of them more than it had.
- **The setting is yours, never a manifest's**: `remote.panes` lives in config.toml, so a manifest, shared or dropped into the folder, can't bring a pane to the phone by itself. Each port is from 1024 to 65535, neither of the app's two, and a pane's own. A change starts the gateway again (`internal/core/remote.go`), and a port that another program holds is left out, with a warning in `remote.log`.
- **An app that writes its own address** into links or codes, as a sign-in link or a QR code, needs to know the phone's: start it with that address as its public one, such as `https://<this machine>.local:7390`.

## 3. Trust

- **Turning it on.** `irie remote on --name Studio` sets `remote.on` and the name the phone shows, through the core's `config` op, which starts the gateway within a second; `irie remote off` stops it.
- **Pairing.** `irie remote pair` opens a six-digit code for ten minutes (`--for` longer) and prints where the phone sets up, with a QR code, then the native app's pairing link with a QR code of its own (§4.1); `--open` shows them in the browser. The code pairs one phone, once. Five wrong codes end it, so a guess has five chances in a million. A paired phone holds a 256-bit token; the machine keeps only its SHA-256, in `remote/devices.json`. `irie remote devices` lists the phones, when each was last used and what its connection last agreed (below), and `irie remote forget` unpairs one, or all.
- **HTTPS with Irie's own authority.** Each machine signs its certificate with Irie's certificate authority, which the phone installs once as a profile from the setup page and trusts in Settings > General > About > Certificate Trust Settings. The authority's certificate carries name constraints (RFC 5280 §4.2.1.10): it can vouch only for `.local`, `home.arpa` and `localhost` names and for private, shared, link-local and loopback addresses, for no e-mail address or URI (each permitted only under `.invalid`, which none can be), and only for TLS servers (its extended key usage), so its key could not stand in for any site on the internet. The server's certificate has the machine's own Bonjour name and local addresses, never a name a client asks for, lasts 397 days, and is made again for an address the network gives the machine later. Apple's verifier accepts the chain for the machine's name and address and refuses it for any other (checked with `security verify-cert` on macOS 14). `irie remote ca export` and `import` share one authority between your machines, so one profile on the phone serves them all.
- **TLS 1.3 and nothing older.** The gateway takes no client below TLS 1.3, and a peer's client no gateway below it (`remote.AppTLS`, `internal/peer`). TLS 1.3 sends the certificates sealed (RFC 8446 §2); TLS 1.2 showed anyone on the network the machine's name, its addresses and the authority's name with every connection, and has no post-quantum key exchange. Every client has TLS 1.3: Go's, and Apple's networking by default since iOS 12.2, well under the app's own iOS 16.4.
- **Keys a quantum computer can't recover later.** The gateway leaves the key exchange to Go, which agrees on the hybrid post-quantum X25519MLKEM768 with any client that offers it: Safari and URLSession from iOS 26, and every Irie peer (`remote.AppTLS`, checked by `internal/peer`'s tests). So what a phone or a peer sends today can't be read later by someone who recorded it and gets a quantum computer that breaks X25519. A phone from before iOS 26 still gets in, on X25519 alone, and it shows: the gateway writes what each phone's and peer's connection agreed in `remote.log` when it first knows and when it changes (`link device=… agreed="TLS 1.3, X25519MLKEM768"`), `irie remote devices` shows the last, and a key exchange such a computer could undo has `(not post-quantum)` after it. The certificates still sign with ECDSA P-256: only someone with such a computer at the time of the connection could forge one, and post-quantum certificates (ML-DSA, which Go 1.27 can make) are not yet something phones' browsers check. Naming `CurvePreferences`, or a `go` line below 1.24 in `go.mod` (GODEBUG `tlsmlkem`), would turn the hybrid off.
- **Checking the profile before trusting it.** The setup page and its profile come over plain HTTP, since the phone can't check HTTPS before it trusts the authority. So a stranger on the same Wi-Fi at that moment could answer for the machine and hand out an authority of their own. `irie remote pair`, its `--open` page and the `pair` op show the first eight bytes of the authority's SHA-256 fingerprint, and the setup page asks the person to compare them with the certificate under the profile's More Details before tapping Install. The comparison counts only against a copy that came another way: the machine's own screen, or a message from it. Matching eight bytes by chance takes about 2^64 tries.
- **Local network only.** The gateway listens on the machine's addresses (`remote.listen` picks one) and answers only requests from its local networks: private, shared, link-local and loopback addresses, and any address on the same link as one of the machine's own, as a phone's global IPv6 address at home is. Everything else gets 403, so a machine with a global IPv6 address, or on a café's Wi-Fi, exposes nothing beyond the network it is on. A VPN such as Mullvad keeps its local-network sharing for it. Reaching it from away from home needs a network that joins the phone to the machines, which this build leaves to you (§6).
- **The firewall's question.** With macOS's firewall on, the gateway listening on the network has macOS ask whether `irie` may accept incoming connections: Allow, or the phone can't reach it. The firewall keeps the answer for the program's signature. A build signed ad hoc, as `go build` signs it, is a new program to it every time, so it asked again after every install; `tools/live.sh` signs `irie` with `irie.sign`'s identity, when one is set (MAC.md), so it asks once. The tests keep a gateway they start on 127.0.0.1, which it asks nothing about.
- **What a phone may do.** A paired phone is trusted as you are at the machine: it starts tasks, and `input` runs whatever its words say, as for any client (CORE.md §3), `:move` and `:setup` included, which do no more than a task could. What it can't reach is the machine's own screen and Irie's settings. A forgotten phone's open streams end within 15 s.
- **What stays on the machine.** The authority's key (`ca-key.pem`) and each phone's notification key (in `devices.json`) are files of the user's, mode 0600. Agents run as the same user, so an agent turned against you could read them: it could then sign certificates for your local names, or push notifications to your phone. Running agents as another user would close that; this build doesn't.

## 4. The app

- **Sessions**: as the machine's own sidebar has them, each machine a section. One space at a time (the header's `spaces`), under chips of its spaces: the space its own screen shows, that of the session shown there (`shown`), unless you pick another on the phone, which holds until the screen goes to another space; the screen's space carries its mark. In it, as the Mac's List view: Pinned, then your groups (the header's `groups`) where the first of their cards is, the groups inside them within them and the cards of none between them, each in the core's order, then Parked; and the Claude Code sessions outside Irie. Pinned and each group fold on the phone. A state change never moves a card. Red when it needs you; the needs filter shows those of every space. A task started on the phone starts in the space it shows (`input`'s `space`).
- **Its colours**: the palette the Mac app draws in, one of Irie's or one made with Make a Theme, which the first machine whose core says one sends in its header (`theme`), light or dark as the phone is, with the agents' own colours worked out in it; Evergreen until one comes. The native app (§4.1) takes it the same way.
- **A session**, in either of two views, picked at its top under its name; the phone keeps the pick for every session:
  - **Browser**: its conversation, as the Mac app draws it; a message box (`send`); while it waits on you, a red card with what it asks and its choices as buttons (`screen`, `keys`), or a key pad.
  - **Term**: its terminal as it is now, live, in its own colours (`subscribe` with `screen`). Where its width fits the phone at a size that reads (three quarters of the size to read it at, or more), as on a phone on its side, it is drawn whole, cell for cell, sitting at the bottom by the prompt. Where it doesn't, as upright, where 144 columns would be under 5 px, its lines wrap at the phone's edge at a size that reads, 12 px until a pinch sets another: a line wraps at a space where it can and goes on under its indent (Claude Code's ⏺ and ⎿ keep their text together), its blanks at the end go, a rule of box lines is cut at the edge, and a box's right edge goes. **Fit** draws it whole whatever the size, **Zoom** wraps it again; a pinch sets the size and a double tap goes between the two, holding the row under the fingers in place. The phone keeps a choice only where it differs from what the width would pick, so a phone turned on its side still draws it whole. Under it, keys to press there (Esc, Tab, Shift-Tab, the arrows, Page Up and Down, Space, Delete and Return, in the order tapped) and the message box; while it waits on you, its choices as buttons above the keys, side by side on a phone on its side. A machine whose Irie is older shows it as plain text, read once a second.
- **Zen**, first among a session's actions, where its core keeps zen (the header's `zen`): the conversation alone, calm. There are no views to pick and no details, and Leave Zen takes the actions' place. A soft line says when another session would like you, and a tap shows it, in zen still. What zen offers comes over the message box, with its two answers. A rest's dot to breathe with rises for 4 s and falls for 6, and stays still under Reduce Motion. The phone holds zen as the client `phone` (DESIGN §4.22). It says so each minute while the session shows, and its zen lapses 2 minutes after it stops; leaving the session ends it. ([zen.md](proposals/zen.md))
- **Actions**: park, freeze, boost, rate, rename, stop the turn, close, each with undo. A close goes at once, as undo brings it back (DESIGN §4.5).
- **A task bar** that starts a task on the machine you pick, with its repo and profile, and takes every word of the task bar's language (`input`, CORE.md §3).
- **Machines**: each paired machine, whether it answers, and Add a machine (its address and a code from that machine). A machine with `vpn.on` shows its Mullvad VPN in a line, with **Connect** or **Disconnect**, which send `:vpn on` or `:vpn off` to it ([extensions.md](proposals/extensions.md) §4.1), in the web app and the native one alike.

It keeps the paired machines in the browser's storage on the phone, and a service worker keeps the app's files, so it opens even while the machine that served it sleeps.

### 4.1 The native app

`ios/Irie.swiftpm` is the same app in SwiftUI, an Xcode app package ([ios/README.md](../ios/README.md) says how to build, sign and install it). It shows what the web app shows, but for the Term view and the spaces, pins and groups of the list, and sends the same calls (§2.1); it differs where a native app can do better:

- **No profile.** It pins Irie's authority for each machine itself. A connection must present a chain that ends in that authority, and the machine's certificate must be valid for the name or address dialed under that authority alone; it trusts no other certificate on the phone, and needs none installed.
- **Pairing by link.** `irie remote pair`, its `--open` page and the `pair` op also give `irie://pair?u=<gateway>&c=<code>&f=<SHA-256 of the authority>&n=<name>` and a QR code of it. Read from the machine's own screen, it carries the whole fingerprint by a channel the person trusts, so the app pins it at once; the phone's camera opens it in the app, or the app's own scanner reads it. With an address and code typed instead, the app shows the first eight bytes of the fingerprint the machine answered with, and sends the code only after the person says they match what `irie remote pair` printed. Either way the address must be one Irie's authority can vouch for (§3), so a link to anywhere else is refused.
- **The token in the Keychain**, readable only on that phone after it is first unlocked; the machines' names, addresses and pinned fingerprints are in its preferences.
- **No zen yet.** Zen comes in the web app first.
- **No notifications yet.** The gateways send Web Push, which reaches only the web app. A native app's notifications come through Apple's own push service, which needs a paid developer account and its key on every machine. Keep the web app on the phone for them.

Installing it takes an Xcode that knows the phone's iOS and an Apple ID to sign it. With a free account the signature lasts seven days, then Xcode installs it again; a paid one lasts a year and opens TestFlight.

## 5. Notifications

Each gateway follows its core's sessions (a `subscribe` of its own) and tells every phone that asked when one needs you, failed or stalled, and, for a phone that asked for them too, when a turn ends. A first look after the gateway or the core starts is not news, so a restart never sends a flood; a question that changes while the session still needs you is. One kind of news about one session goes out at most every 20 s, with the session's name, what it asks or did (cut at 200 characters), and the machine; a tap opens the session.

They go through the phone's own push service (Apple's, for an iPhone on iOS 16.4 or later with the app on its Home Screen), as Web Push has it: RFC 8030 for the push, RFC 8291 for encrypting each message to the phone, RFC 8292 (VAPID) for signing the request. A subscription is bound to one key, and every machine pushes to it, so the app makes that key itself, a P-256 pair, and gives each machine the subscription and the key. A machine keeps them with the phone in `devices.json`, and posts only to the browsers' push services (Apple's, Google's, Mozilla's and Microsoft's hosts, on port 443), so a subscription can't point it at anything else; a push service's refusal reaches the phone as its status alone. A subscription the push service no longer has (404, 410) is dropped. Each VAPID token lasts 12 hours and is reused, as Apple asks. Pushes leave the machine for the push service over the internet, a VPN's tunnel included; nothing comes in.

## 6. Next

- Reaching the machines from away from home: a mesh network such as Tailscale joins them, but on iOS only one VPN runs at a time, so it means choosing it over Mullvad on the phone, or Mullvad through it.
- Helpers' own conversations, and teammates.
- Notifications in the native app, through Apple's push service, once there is a paid developer account.

## 7. Files

| Path | What |
|---|---|
| `internal/remote` | The gateway: `remote.go` (server, relay), `panes.go` (the panes on the phone, §2.2), `certs.go` (authority, certificates, profile), `devices.go` (pairing, tokens), `push.go` (notifications), `qr.go` |
| `internal/remote/web` | The app: `index.html`, `app.js`, `app.css`, `js/`, `manifest.webmanifest`, `sw.js`, `setup.html`, and icons that `go run ./tools/mkicon -phone internal/remote/web` draws |
| `ios/Irie.swiftpm` | The native app (§4.1): `Package.swift`, `Sources/` and its icon, which `go run ./tools/mkicon -ios ios/Irie.swiftpm/Sources/Assets.xcassets/AppIcon.appiconset` draws; `ios/README.md` |
| `internal/core/remote.go` | The core keeps the gateway's window |
| `internal/core/screen.go` | `screen` and `keys` |
| `internal/core/screenfeed.go` | The live terminal: `subscribe` with `screen` |
| `internal/remote/web/js/term.js` | The Term view: the screen frames drawn cell by cell, whole or wrapped to read, the zoom, the plain-text fallback |
| `internal/remote/web/js/list.js` | The list as the Mac's sidebar draws it: the space shown, which follows the machine's screen, and Pinned and your groups in it |
| `tools/phonepreview` | The app against a fake machine, for working on it and drawing it with no phone: the gateway on the Windows app's fake core (`internal/winapp/fixture`), with a conversation and a terminal for each session, already paired; `go run ./tools/phonepreview -dir internal/remote/web` |
| `cmd/irie/remote.go` | `irie remote` |
| `$XDG_STATE_HOME/irie/remote/` | `ca.pem`, `ca-key.pem` (0600), `devices.json`, `pairing.json`, `machine.json`; `remote.log` beside it |
