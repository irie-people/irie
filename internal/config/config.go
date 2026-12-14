// Package config loads Irie's TOML config (DESIGN §5.5). Every key is
// optional, and an unknown key is an error that names it. This version knows
// the ui, spawn, profiles, local, route, repos, worktree, tmux, journal,
// hold, usage, dog, trod, remote and skills sections.
package config

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"github.com/irie-people/irie/internal/arch"
	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/route"
	"github.com/irie-people/roots"
)

type Config struct {
	UI       UI                 `toml:"ui"`
	Spawn    Spawn              `toml:"spawn"`
	Profiles map[string]Profile `toml:"profiles"`
	// Agents are the user's named agents, by name (DESIGN §4.25).
	Agents    map[string]Agent `toml:"agents,omitempty"`
	Local     Local            `toml:"local"`
	Route     Route            `toml:"route"`
	Bench     Bench            `toml:"bench"`
	Repos     Repos            `toml:"repos"`
	Worktree  Worktree         `toml:"worktree"`
	Tmux      Tmux             `toml:"tmux"`
	Journal   Journal          `toml:"journal"`
	Context   Context          `toml:"context"`
	Hold      Hold             `toml:"hold"`
	Usage     Usage            `toml:"usage"`
	Lock      Lock             `toml:"lock"`
	Skills    Skills           `toml:"skills"`
	Dog       Dog              `toml:"dog"`
	Trod      Trod             `toml:"trod"`
	Lid       Lid              `toml:"lid"`
	Arch      Arch             `toml:"arch"`
	Remote    Remote           `toml:"remote"`
	Place     Place            `toml:"place"`
	Peers     map[string]Peer  `toml:"peers"`
	Env       Env              `toml:"env"`
	Learn     Learn            `toml:"learn"`
	Alerts    Alerts           `toml:"alerts"`
	VPN       VPN              `toml:"vpn"`
	Browser   Browser          `toml:"browser"`
	Anon      Anon             `toml:"anon"`
	Markets   Markets          `toml:"markets"`
	Variorum  Variorum         `toml:"variorum"`
	Mail      Mail             `toml:"mail"`
	Extension Extension        `toml:"extension"`
	Yoink     Yoink            `toml:"yoink"`
	Chat      Chat             `toml:"chat"`
	Obsidian  Obsidian         `toml:"obsidian"`
	Jammin    Jammin           `toml:"jammin"`
	Plugins   Plugins          `toml:"plugins"`

	Materialize Materialize `toml:"materialize"`
}

// Plugins are Irie's plugins (DESIGN §4.17, internal/plugins): sets of
// features that go on and off together. A plugin that is off turns all of
// its parts off, whatever their own switches say.
type Plugins struct {
	// VPN is the VPN in every client and the :vpn words, for whichever VPN
	// vpn.provider names (DESIGN §4.18). vpn.on is its part's own switch.
	VPN bool `toml:"vpn"`
	// Privacy is anonymous research over Mullvad and Tor, Mullvad Browser
	// for agents and the dead man's switch guide. Each part keeps its own
	// switch too.
	Privacy bool `toml:"privacy"`
	// Writing is writing in Variorum: :write and the skill its sessions run
	// (docs/proposals/writers.md).
	Writing bool `toml:"writing"`
	// Markets is a map of your own market research: the page in
	// markets.folder in the Mac app's Markets window, and :markets.
	Markets bool `toml:"markets"`
	// Mail is Irie's own mail client: Gmail, Proton Mail and other IMAP
	// accounts in one list, each in a colour of its own
	// (docs/proposals/mail.md).
	Mail bool `toml:"mail"`
	// Bitwarden fills sign-in pages in the Mac app's plugin panes from the
	// person's Bitwarden vault. The Mac app unlocks it with their master
	// password and keeps the panes' logins in its own memory: the core
	// never sees one.
	Bitwarden bool `toml:"bitwarden"`
	// Terms is Terms in short: what a site's terms of service mean for
	// you, read by Irie's own code, in the Mac app's Terms tab, irie terms
	// and the browser extension (docs/proposals/browser-extension.md).
	Terms bool `toml:"terms"`
	// Extension is Irie in your own browser: a browser extension with the
	// tools of Irie's plugins, the first of them Terms in short.
	Extension bool `toml:"extension"`
	// Yoink downloads a video, or its sound, from a link: yt-dlp, pinned,
	// run by the core into yoink.folder. Off until asked, so a new Irie
	// downloads from no site of its own accord.
	Yoink bool `toml:"yoink"`
	// Chat is team and community chat beside the sessions: Discord and
	// Slack through bots of the person's own, and agents' drafts the person
	// sends (docs/proposals/chat.md).
	Chat bool `toml:"chat"`
	// Obsidian is an Obsidian vault beside the sessions: its notes in the
	// Mac app's Vault cards, read and written by Irie itself, and the
	// notepad kept as a note in it, both ways. It does nothing until
	// obsidian.vault names the vault.
	Obsidian bool `toml:"obsidian"`
	// Founding is the founding documents: the Declaration of
	// Independence, the Constitution and the Bill of Rights as the
	// National Archives transcribes them, and the Freedom of Information
	// Act as the United States Code sets it out, in the Mac app's Founding
	// tab and the founding-documents skill, kept on a local chain. Off
	// until asked.
	Founding bool `toml:"founding"`
	// Jammin is music beside the sessions, in the Mac app's Jammin tab:
	// Spotify through an app of the person's own, and the Music app on
	// this Mac, one source at a time (docs/proposals/jammin.md). It does
	// nothing until a client asks.
	Jammin bool `toml:"jammin"`
	// Manifests are the switches of your own plugins, those from the
	// manifests in the plugins folder, by the manifest's name
	// (docs/proposals/plugin-panes.md). One the table doesn't name is on.
	Manifests map[string]bool `toml:"manifests,omitempty"`
}

// ManifestOn says whether the plugin of your own from the manifest named
// name is on: plugins.manifests.<name>, on when unset.
func (p Plugins) ManifestOn(name string) bool {
	on, set := p.Manifests[name]
	return on || !set
}

// Markets is the markets plugin's map (DESIGN §4.17).
type Markets struct {
	// Folder holds the map: its index.html is the page the Markets window
	// shows, and :markets TASK starts a session there. "" = none chosen
	// yet.
	Folder string `toml:"folder"`
}

// Variorum is the writing plugin's Variorum tab (docs/proposals/writers.md).
type Variorum struct {
	// Tab shows the note a writing session works on in the Mac app's right
	// sidebar. Off, :write sessions still get Variorum's door.
	Tab bool `toml:"tab"`
}

// MarketsOn says whether the markets plugin runs: plugins.markets, with
// the plugin built in.
func (c Config) MarketsOn() bool { return MarketsBuilt && c.Plugins.Markets }

// MailOn says whether the mail plugin runs: plugins.mail, with the plugin
// built in.
func (c Config) MailOn() bool { return MailBuilt && c.Plugins.Mail }

// BitwardenOn says whether the Bitwarden plugin runs: plugins.bitwarden,
// with the plugin built in.
func (c Config) BitwardenOn() bool { return BitwardenBuilt && c.Plugins.Bitwarden }

// ExtensionOn says whether the browser extension plugin runs:
// plugins.extension, with the plugin built in.
func (c Config) ExtensionOn() bool { return ExtensionBuilt && c.Plugins.Extension }

// TermsOn says whether Terms in short runs: plugins.terms, with the
// plugin built in.
func (c Config) TermsOn() bool { return TermsBuilt && c.Plugins.Terms }

// YoinkOn says whether the yoink plugin runs: plugins.yoink, with the
// plugin built in.
func (c Config) YoinkOn() bool { return YoinkBuilt && c.Plugins.Yoink }

// ChatOn says whether the chat plugin runs: plugins.chat, with the plugin
// built in.
func (c Config) ChatOn() bool { return ChatBuilt && c.Plugins.Chat }

// ChatAgentsOn says whether agents may use the chat: chat.agents, with the
// plugin on.
func (c Config) ChatAgentsOn() bool { return c.ChatOn() && c.Chat.Agents }

// FoundingOn says whether the founding plugin runs: plugins.founding, with
// the plugin built in.
func (c Config) FoundingOn() bool { return FoundingBuilt && c.Plugins.Founding }

// VPNOn says whether VPN control runs: vpn.on, with the VPN plugin built
// in and on.
func (c Config) VPNOn() bool { return VPNBuilt && c.Plugins.VPN && c.VPN.On }

// AnonOn says whether +anon and +tor tasks run: anon.on, with the privacy
// plugin built in and on.
func (c Config) AnonOn() bool { return PrivacyBuilt && c.Plugins.Privacy && c.Anon.On }

// BrowserOn says whether Claude Code sessions get Irie's browser:
// browser.connector, with the privacy plugin built in and on.
func (c Config) BrowserOn() bool {
	return PrivacyBuilt && c.Plugins.Privacy && c.Browser.Connector == "on"
}

// Lid is a MacBook's lid (DESIGN §4.12). macOS sleeps a MacBook the
// moment its lid closes, whatever else keeps it awake, so the core turns
// the Mac's sleep off while sessions work, through the rule `irie setup
// lid` installs, and back on once they are through: with the lid closed
// by then, the Mac sleeps at once.
type Lid struct {
	// Awake is work, to stay awake with the lid closed while a session
	// works or waits on background work of its own, or the trod bot keeps
	// the Mac awake; always, for as long as the core runs; or off, to
	// sleep when macOS would.
	Awake string `toml:"awake"`
	// Grace is how long the Mac stays awake after the last work stops,
	// for work that comes straight back, such as a jot the dog sends on.
	Grace time.Duration `toml:"grace"`
	// Battery is a percent: on battery below it, the Mac may sleep, at
	// once with the lid closed. 0 = down to empty.
	Battery int `toml:"battery"`
}

// The lid's awake modes.
const (
	LidWork   = "work"
	LidAlways = "always"
	LidOff    = "off"
)

// VPN is VPN control (DESIGN §4.18): the VPN's state in every client, and
// the :vpn words to change it, for the VPN that Provider names.
type VPN struct {
	On bool `toml:"on"` // show the VPN in Irie and take the :vpn words
	// Provider is the VPN: one of VPNKinds that this copy offers
	// (VPNOffered), the first of them by default.
	Provider string `toml:"provider"`
	// Mullvad is the mullvad CLI, for provider mullvad and anonymous
	// research; "" = PATH, then /usr/local/bin and /usr/bin.
	Mullvad string `toml:"mullvad"`
	// CLI is another provider's own command, when it isn't where Irie
	// looks: tailscale, netbird, warp-cli, nordvpn, Cisco's vpn,
	// globalprotect, forticlient, scutil or nmcli. "" = where its app puts
	// it.
	CLI string `toml:"cli"`
	// Server is what the VPN connects to: Cisco Secure Client's host,
	// GlobalProtect's portal, FortiClient's connection, or for system the
	// VPN's name in System Settings › VPN or NetworkManager. "" = the VPN's
	// own choice.
	Server string `toml:"server"`
	// Status, Connect and Disconnect are provider command's commands, each
	// a program and its arguments: Status prints the VPN's state, which
	// Connected (and Connecting, when set) match as regular expressions.
	Status     []string `toml:"status"`
	Connect    []string `toml:"connect"`
	Disconnect []string `toml:"disconnect"`
	Connected  string   `toml:"connected"`
	Connecting string   `toml:"connecting"`
}

// VPNKinds are the VPNs Irie drives (internal/vpn), as vpn.provider names
// them, in the order they show.
var VPNKinds = []string{"mullvad", "tailscale", "netbird", "warp", "nordvpn", "cisco", "globalprotect", "forticlient", "system", "command"}

// VPNOffered are the VPNs this copy offers: brand.VPNs, or all of them
// when it names none.
func VPNOffered() []string { return offeredVPNs(brand.VPNs) }

func offeredVPNs(list string) []string {
	if strings.TrimSpace(list) == "" {
		return slices.Clone(VPNKinds)
	}
	var out []string
	for _, k := range strings.Split(list, ",") {
		if k = strings.TrimSpace(k); k != "" && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// Browser is Irie's browser connector (DESIGN §4.15): a real browser,
// Mullvad Browser by default, that Claude Code sessions drive through
// Irie's own MCP server, `irie browser`, for pages a plain fetch cannot
// read. Off until the user turns it on, as `irie setup browser` does.
type Browser struct {
	Connector string        `toml:"connector"` // on | off: give Claude Code sessions the browser
	Path      string        `toml:"path"`      // the browser's executable; "" = Mullvad Browser where its installers put it
	Headless  bool          `toml:"headless"`  // run it without a window
	Idle      time.Duration `toml:"idle"`      // close it after this long without a call; 0 = keep it open
	Proxy     string        `toml:"proxy"`     // send its traffic through this SOCKS5 proxy, socks5://host:port; "" = none
	Search    string        `toml:"search"`    // the search tool's address, with %s for the query
}

// BrowserConnectors are the values of browser.connector.
var BrowserConnectors = []string{"on", "off"}

// Anon is anonymous research (DESIGN §4.16): a task typed with +anon or
// +tor runs in a compartment, a line of inquiry with an exit of its own
// that nothing else of the user's uses, and gets search and fetch through
// it, while the paths around it are shut.
type Anon struct {
	On          bool     `toml:"on"`           // take +anon and +tor tasks; irie setup anon turns it on
	Route       string   `toml:"route"`        // mullvad | tor: how a +anon task's new compartment leaves
	Countries   []string `toml:"countries"`    // Mullvad exits only in these countries, by code such as "se"; [] = any
	Owned       bool     `toml:"owned"`        // Mullvad exits only on servers Mullvad owns, not rents
	Search      bool     `toml:"search"`       // run Irie's SearXNG for the search tool, once installed
	SearchPort  int      `toml:"search_port"`  // SearXNG's port on 127.0.0.1
	SearchRoute string   `toml:"search_route"` // mullvad | tor: where SearXNG asks the engines from
	Browser     bool     `toml:"browser"`      // give anonymous tasks Irie's browser through their exit, when Mullvad Browser is installed
	Tor         string   `toml:"tor"`          // the tor executable; "" = PATH, then Homebrew's and Linux's places
	TorPort     int      `toml:"tor_port"`     // the first of the Tor compartments' SocksPorts on 127.0.0.1
}

// Place is where a task typed here starts when its words do not say
// (docs/proposals/multi-host.md §4.3): ^name always picks the machine.
type Place struct {
	// Mode is local, for every task here, or auto: a task goes to a peer
	// that can run it the same way while this machine is busy and the
	// peer has clearly more room.
	Mode string `toml:"mode"`
	// HeadroomCPUs and HeadroomGiB are what this machine keeps free: it is
	// busy once the work waiting to run leaves fewer CPUs, or less memory
	// is free.
	HeadroomCPUs int `toml:"headroom_cpus"`
	HeadroomGiB  int `toml:"headroom_gib"`
}

// The place modes.
const (
	PlaceLocal = "local"
	PlaceAuto  = "auto"
)

// Peer is what this machine says of one of its peers, by the name it pairs
// with in `irie peer add`; peers.json keeps the pairing itself.
type Peer struct {
	// Repos are the @names a task placed there by auto may name; a task
	// with no @ goes too. You keep these repos cloned there, under the
	// same names in its [repos], with the hooks they need.
	Repos []string `toml:"repos"`
	// SSH is its ssh name, which fetches a finished task's branch back;
	// "" is the one `irie peer add --ssh` paired over.
	SSH string `toml:"ssh"`
}

// Skills are the skills that come with Irie (docs/proposals/skills.md):
// Claude Code sessions get them as a plugin named irie, for that session
// only, and run them as /irie:<name>.
type Skills struct {
	Enabled  bool     `toml:"enabled"`  // false = hand agents no skills
	Disabled []string `toml:"disabled"` // skills to leave out, such as ["present"]
}

// Arch is Irie's arch agents (DESIGN §4.11): helpers that go with every
// Claude Code session Irie starts. Their charges are part of Irie
// (internal/arch); here you choose who goes with you.
type Arch struct {
	Mikael  Mikael  `toml:"mikael"`
	Gabriel Gabriel `toml:"gabriel"`
	Raphael Raphael `toml:"raphael"`
	Raguel  Raguel  `toml:"raguel"`
}

// NightOrder is the night_order of the arch agent name (DESIGN §4.25), 0
// for none or for a name that is none of theirs.
func (a Arch) NightOrder(name string) int {
	switch name {
	case "mikael":
		return a.Mikael.NightOrder
	case "gabriel":
		return a.Gabriel.NightOrder
	case "raphael":
		return a.Raphael.NightOrder
	case "raguel":
		return a.Raguel.NightOrder
	}
	return 0
}

// Mikael is the first arch agent: a helper who stands with you against evil
// and for the good you want to see in the world. With every Claude Code session he puts his word in front
// of the agent as it starts and is on call as the mikael agent; at the
// door he weighs each call that could do harm that can't be taken back
// before it runs, and stops one that would do evil.
type Mikael struct {
	On   bool     `toml:"on"`   // go with every Claude Code session Irie starts
	Door bool     `toml:"door"` // weigh each call that could do harm that can't be taken back before it runs
	Good []string `toml:"good"` // the good you want to see in the world, in your own words; every agent hears it
	// NightOrder is his night's place in the user's order of the nights
	// (DESIGN §4.25), for the night job that trains him; 0 is none.
	NightOrder int `toml:"night_order"`
}

// Gabriel is the arch agent who carries your focus to the machine. While
// you are at your computer and it is busy, what you are working on comes
// first: the session you are looking at or messaged lately, and the app in
// front. Every other session's processes, and your other heavy apps, step
// back into macOS's background state until it is calm again or you walk
// away. The tab you are on comes first of all: while it works the machine,
// the rest of your focus steps back for it too. macOS lets a process slow
// another of its user's down and undo it, but not raise one, and gives no
// way to set memory aside, so the others step back instead.
type Gabriel struct {
	On      bool          `toml:"on"`      // give your focus the machine first while it is busy
	Outside bool          `toml:"outside"` // slow your heavy apps outside Irie too, not only Irie's sessions
	Away    time.Duration `toml:"away"`    // with no keyboard or mouse for this long you are away, and nothing is held back; 0 = always at the computer
	Word    time.Duration `toml:"word"`    // a session you message or start stays in your focus this long
	Heavy   float64       `toml:"heavy"`   // heavy from this share of one CPU, in percent: an app outside Irie, which is slowed; the tab you are on, for which the rest of your focus steps back; or a boosted session after its turn, for which the others still step back
	Spare   []string      `toml:"spare"`   // apps never slowed, by name, such as zoom.us or Music
	Boost   time.Duration `toml:"boost"`   // how long a boost lasts: your focus gets the machine first whether it is busy or not
	Always  bool          `toml:"always"`  // boost whenever you are at the computer, busy or not: the rest runs slower even when the machine has room to spare
	Guard   bool          `toml:"guard"`   // turn away an agent's call that would put a window in front of you or on the desktop you are on
	Busy    float64       `toml:"busy"`    // busy with this many CPUs free or fewer; 0 = his own line, which he tunes (1 to start)
	Calm    float64       `toml:"calm"`    // calm again once this many CPUs are free for 30s; 0 = his own line, which he tunes (2 to start)
	Tune    bool          `toml:"tune"`    // each night while you are away, replay the day and move his own lines a small step at most
	// NightOrder is his tune's place in the user's order of the nights
	// (DESIGN §4.25); 0 is none, and then his tune, a moment's work, holds
	// no night back.
	NightOrder int `toml:"night_order"`
}

// Raphael is the arch agent who heals. He restarts a part of Irie that
// stops answering: the Mac app and the sidebars after ui.freeze_dog, and
// the core after Core. He looks over the computer every Every, and says in
// plain words, with advice, what slows it down, fills it up or may have
// got in; he fixes a thing only on your OK, one at a time, and shows first
// what he will run.
type Raphael struct {
	On    bool          `toml:"on"`    // restart what stops answering, and look over the computer by himself
	Core  time.Duration `toml:"core"`  // how long the core's own loop may stand still before he restarts the core; 0 = never
	Every time.Duration `toml:"every"` // how often he looks over the computer by himself; 0 = only when asked
	Known []string      `toml:"known"` // startup items you know, by label, plist or program, which he no longer flags
	// Rest is whether he rests idle cards while memory is short: their
	// agents end, and their cards stay, conversation and all, until they
	// are opened or sent a message (DESIGN §4.3).
	Rest bool `toml:"rest"`
	// Lessons is whether he drafts lessons by himself in his sleep: once a
	// night while you are away, a local model on this computer drafts them
	// from what agents failed at most, and they wait for your pick (DESIGN
	// §4.11). It costs no tokens.
	Lessons bool `toml:"lessons"`
	// NightOrder is his night's place in the user's order of the nights
	// (DESIGN §4.25); 0 is none.
	NightOrder int `toml:"night_order"`
}

// Raguel is the arch agent who holds the council. He tallies what the
// agents did and what it cost, by the journal, with no tokens; every Every,
// at a quiet time, or when you ask, he holds a council: one session that
// runs as him (+raguel) reads the tally and brings you up to Plans plans,
// each for you to say yes or no to. A yes starts the plan as a jot.
type Raguel struct {
	On     bool          `toml:"on"`     // the tally, the council and his row; off, he does nothing
	Every  time.Duration `toml:"every"`  // how often he holds a council by himself; 0 = only when asked
	Plans  int           `toml:"plans"`  // the most plans a council brings, from 1 to MaxRaguelPlans
	Folder string        `toml:"folder"` // where the council works and the minutes go; "" = ~/Documents/<Irie> Council
	// Local holds the council with a local model on this computer, in one
	// call and no session, rather than a +raguel session: it costs no
	// tokens, but it reads only the tally, and it sits by himself only in
	// the arch agents' sleep, at night while you are away (DESIGN §4.11).
	Local bool `toml:"local"`
	// NightOrder is his night's place in the user's order of the nights
	// (DESIGN §4.25); 0 is none.
	NightOrder int `toml:"night_order"`
}

// MaxRaguelPlans is the most plans a council may bring.
const MaxRaguelPlans = 10

// MinRaphaelCore is the shortest arch.raphael.core: a core may be busy for
// a moment, on a busy machine for many.
const MinRaphaelCore = 30 * time.Second

// MaxBoost is the longest a boost may last, so none is ever forgotten.
const MaxBoost = 12 * time.Hour

// GabrielSpare are the apps Gabriel never slows until you write your own
// list: calls, music, video and recording, which must not stutter.
func GabrielSpare() []string {
	return []string{"zoom.us", "FaceTime", "Microsoft Teams", "Webex", "Slack", "Discord", "Music", "Spotify", "QuickTime Player", "OBS", "Logic Pro", "GarageBand", "Final Cut Pro"}
}

// Env is the environment of a server that the Mac app starts (DESIGN §7.2).
type Env struct {
	// Capture is login-shell, to start it with the environment of the
	// person's login shell, as a terminal has it; or none, for the app's
	// own, which lacks the PATH of the shell's startup files.
	Capture string `toml:"capture"`
}

// Remote is the phone app (docs/PHONE.md): this machine's Irie, served over
// HTTPS on its local network to the phones paired with it. The core keeps
// `irie remote serve` running while it is on.
type Remote struct {
	On     bool   `toml:"on"`     // serve the phone app
	Port   int    `toml:"port"`   // its one port: the app over HTTPS, and its setup page over plain HTTP
	Name   string `toml:"name"`   // what the phone calls this machine; "" = its host name
	Listen string `toml:"listen"` // the address to listen on, such as 192.168.1.20; "" = every address of this machine
	// Link is a page of the person's own that the phone app's home screen
	// links to from its header, such as their links page; "" = none.
	Link      string `toml:"link"`
	LinkLabel string `toml:"link_label"` // the words on it; "" = Links
	// Panes are the web panes of the plugins folder that phones reach,
	// each over HTTPS at a port of its own (docs/PHONE.md §2.2): a pane's
	// id, its plugin's name, a dot and the pane's, and the port, as
	// "invoices.invoices" = 7390.
	Panes map[string]int `toml:"panes"`
}

// DefaultRemotePort is the phone app's one port: the app over HTTPS, and
// its setup page over plain HTTP.
const DefaultRemotePort = 7387

// Auto is the profile name of Irie's router (DESIGN §6.4): a task spawned
// on it runs on the profile with the lowest cost per success.
const Auto = "auto"

// Route is how auto picks a profile, and what goes with it (DESIGN §6.4).
type Route struct {
	Profiles    []string `toml:"profiles"`     // what auto chooses between
	MinAccuracy float64  `toml:"min_accuracy"` // a profile below this for a task's class is never chosen
	// LocalMinAccuracy is min_accuracy for a local model's profile: a local
	// model costs no tokens, so a miss costs only a retry, and its floor can
	// sit lower to hand it more of the work.
	LocalMinAccuracy float64                       `toml:"local_min_accuracy"`
	PriorWeight      int                           `toml:"prior_weight"`  // how many outcomes the starting accuracies count as
	Pressure         float64                       `toml:"pressure"`      // from this much of the plan's five hours used, in percent, cloud tokens cost more
	Failover         bool                          `toml:"failover"`      // carry on a task on a cheaper profile when its session hits a usage limit
	Delegate         bool                          `toml:"delegate"`      // tell Claude Code sessions they can hand subtasks to cheaper profiles
	DelegateMode     string                        `toml:"delegate_mode"` // the permission mode of a delegated session
	Accuracy         map[string]map[string]float64 `toml:"accuracy"`      // starting guesses: first-time success, by profile and class
	Cost             map[string]float64            `toml:"cost"`          // starting guesses: a task's cost relative to one on +claude
	Words            route.Words                   `toml:"words"`         // what makes a task small, medium or hard
	Embed            RouteEmbed                    `toml:"embed"`         // a class from the tasks given one before
}

// RouteEmbed is how a task takes its class from the tasks given one before
// (DESIGN §6.4): the nearest of them by an embedding model, which an
// Ollama server runs.
type RouteEmbed struct {
	Model string `toml:"model"` // the embedding model; "" = route.words alone give classes
	URL   string `toml:"url"`   // the Ollama server that runs it
	// Near is the least cosine at which the nearest task decides; below it
	// the task is unlike any, and route.words give its class.
	Near float64 `toml:"near"`
}

// Prior returns where a profile starts, for the router.
func (r Route) Prior(profile string) (route.Prior, bool) {
	acc, ok := r.Accuracy[profile]
	if !ok {
		return route.Prior{}, false
	}
	cost, ok := r.Cost[profile]
	if !ok {
		return route.Prior{}, false
	}
	return route.Prior{Accuracy: maps.Clone(acc), Cost: cost}, true
}

// Priors returns the priors of the route's profiles.
func (r Route) Priors() map[string]route.Prior {
	out := map[string]route.Prior{}
	for _, p := range r.Profiles {
		if pr, ok := r.Prior(p); ok {
			out[p] = pr
		}
	}
	return out
}

// Bench is how a bench runs (DESIGN §6.6): several sessions of one
// profile do the same task, each on its own, then a judge scores each,
// makes the one result from the best of them, and rewrites the profile's
// playbook, the rules its agents read at the start of every task.
type Bench struct {
	Runs    int           `toml:"runs"`    // how many sessions do the task
	Judge   string        `toml:"judge"`   // the profile that judges them and makes the result
	Pass    int           `toml:"pass"`    // a run scored this or more, of 100, is rated good
	Timeout time.Duration `toml:"timeout"` // a run still at work after this is stopped and judged as it stands, unless its bench has its own (ctl bench --timeout)
	Rules   int           `toml:"rules"`   // the most rules a playbook keeps
	// Close closes a bench's runs and judge once its verdict is in: they
	// go to the history, and the bench keeps their scores.
	Close bool `toml:"close"`
}

// MaxBenchRuns is the most sessions one bench runs.
const MaxBenchRuns = 8

// Permission modes Claude Code takes (--permission-mode).
var PermissionModes = []string{"acceptEdits", "auto", "bypassPermissions", "default", "dontAsk", "plan"}

type UI struct {
	SidebarWidth int    `toml:"sidebar_width"` // columns
	FocusKey     string `toml:"focus_key"`     // tmux key that toggles sidebar and slot
	FlipKey      string `toml:"flip_key"`      // tmux key that flips the slot between conversation and terminal; "" for none
	View         string `toml:"view"`          // what the slot shows first: conversation | terminal
	MaxSubRows   int    `toml:"max_sub_rows"`
	RedOnDone    bool   `toml:"red_on_done"`
	Ghostty      string `toml:"ghostty"` // auto | off
	Theme        string `toml:"theme"`   // the palette of the sidebar and the slot, one of Themes
	// HelperStyle is how a view draws a helper beside its session: as
	// cards and plain words (browser) or as a terminal (terminal).
	HelperStyle string `toml:"helper_style"`
	// FreezeDog is how long Irie's window may leave the freeze dog's ping
	// unanswered before the dog force quits it and opens it again; 0 =
	// never (DESIGN §2.4).
	FreezeDog time.Duration `toml:"freeze_dog"`
	// NewTabs is where a new session goes in the list (DESIGN §4.1): last,
	// first (just under Pinned), or next, after the session that started
	// it and the cards it started before, as a browser opens tabs beside
	// the one they came from, in the order they opened.
	NewTabs string `toml:"new_tabs"`
	// Bar is what the strip under the terminal shows (DESIGN §2.10): cheer,
	// phrases of encouragement, or tips, tips for those new to it, one at a
	// time. Its default is the brand's (internal/brand), which a company's
	// copy may set to tips.
	Bar string `toml:"bar"`
	// TerminalLinks is where a link ⌘-clicked in one of the Mac app's
	// terminals opens (docs/MAC.md, Links in the terminal): rolodex, the
	// session's own panes, a page on a Browser card and a file of text on
	// its Code card; or browser, the Mac's default browser, and a file's
	// own app. ⇧⌘-click opens it in the other.
	TerminalLinks string `toml:"terminal_links"`
}

// NewTabs are the places ui.new_tabs puts a new session.
var NewTabs = []string{"last", "first", "next"}

// Bars are what ui.bar may show.
var Bars = []string{"cheer", "tips"}

// TerminalLinks are the places ui.terminal_links opens a link in, the
// default first.
var TerminalLinks = []string{"rolodex", "browser"}

// MinFreezeDog is the shortest ui.freeze_dog: a window busy for a moment,
// as when the machine pages, is not frozen.
const MinFreezeDog = 3 * time.Second

// HelperStyles are the ways ui.helper_style draws a helper.
var HelperStyles = []string{"browser", "terminal"}

// Themes are the sidebar's palettes (DESIGN §5.5), the Mac app's, which the
// design library keeps (github.com/irie-people/roots, tokens.json). Each has a light and a dark
// set; the terminal's background picks one.
var Themes = roots.IDs()

type Spawn struct {
	DefaultProfile string        `toml:"default_profile"`
	DefaultCwd     string        `toml:"default_cwd"` // "" = a new scratch dir per task
	ReadyTimeout   time.Duration `toml:"ready_timeout"`
	HideTmux       bool          `toml:"hide_tmux"`
	CloseWhenDone  bool          `toml:"close_when_done"` // close a session once its turn ends and it stays quiet for close_delay
	CloseDelay     time.Duration `toml:"close_delay"`     // how long a finished session waits before it closes
	// ShellAfterExit leaves the user's login shell in an agent's terminal
	// once the agent exits by itself, in its folder, under its last
	// screen, as a terminal's shell goes on after a program in it ends
	// (DESIGN §2.3); off, the pane dies with the agent.
	ShellAfterExit bool `toml:"shell_after_exit"`
	// Teammates is what Claude Code sessions do with agent teams: run each
	// teammate in a terminal pane of its own, which the Mac app shows beside
	// its session (panes), or start no teams (off).
	Teammates string `toml:"teammates"`
	// FollowUpWindow is how long after a jot another jot that reads as
	// more for it goes to its agent instead of starting one (DESIGN §4.2);
	// 0 starts every jot as a task of its own. FollowUpDelay is how long
	// such a jot waits before it is typed to the agent, so that it can
	// still be taken back and started apart.
	FollowUpWindow time.Duration `toml:"follow_up_window"`
	FollowUpDelay  time.Duration `toml:"follow_up_delay"`
	// Preferences are how you like agents to work, a line each, such as
	// how short a text they send you should be. Every session is told them
	// as it starts (DESIGN §4.2). Your own list replaces the built-in one,
	// and an empty one tells nothing.
	Preferences []string `toml:"preferences"`
}

// Preferences are what every session is told about how you like agents to
// work, until you write your own: a text or notification it sends you reads
// at a glance.
func Preferences() []string {
	return []string{
		"Keep any text or notification you send the user short enough to take in at a glance on a phone: the point or the ask first, in one plain sentence, then no more than three short lines, with steps numbered, one action each. Leave out background and asides; put anything longer on a page they can open on the phone, and send its link.",
	}
}

// TeammateModes are the values of spawn.teammates.
var TeammateModes = []string{"panes", "off"}

// Agent is one of the user's named agents (DESIGN §4.25): a lasting
// specialist of their own, whose charge (agent.md), memory and nights live
// in its home, a folder of theirs.
type Agent struct {
	// Home is the agent's folder, a /… or ~/… path.
	Home string `toml:"home"`
	// Night is the command its night runs: in its turn while the arch
	// agents sleep, after them, once a night (DESIGN §4.11). None: Irie runs
	// no night for it.
	Night []string `toml:"night"`
	// NightOrder puts its night in the user's order (DESIGN §4.25), with
	// the arch agents' (arch.NAME.night_order): those with one sleep
	// first, the lowest first, each named agent waiting while the night of
	// one before it is held back; then the arch agents with none, then the
	// rest, the agent whose last night is oldest first. 0, the default, is
	// none.
	NightOrder int `toml:"night_order"`
	// Allow are permission rules, as Claude Code writes them, such as
	// "Bash(irie ctl list:*)", that the sessions which run as the agent
	// use without asking. They are the user's to give, here, rather than
	// in its charge, which the agent can write itself.
	Allow []string `toml:"allow"`
	// Front makes the agent the orchestrator (DESIGN §4.25): while a
	// session of its is ready, each plain task typed in a task bar goes to
	// it first, for it to hand on. One agent at most.
	Front bool `toml:"front"`
	// FrontTimeout is how long the front door waits for the orchestrator to
	// hand a task on before Irie starts the task itself; 0 takes
	// DefaultFrontTimeout.
	FrontTimeout time.Duration `toml:"front_timeout"`
}

// DefaultFrontTimeout is how long the front door waits for the
// orchestrator when its agent's front_timeout says nothing.
const DefaultFrontTimeout = time.Minute

// MaxFrontTimeout is the longest an agent's front_timeout may be: a task
// waits that long at most before it starts.
const MaxFrontTimeout = 10 * time.Minute

// AgentProfile is the profile that +name starts a session of the named
// agent name on (DESIGN §4.25), when the config has none of that name: its
// director's, which its charge names ("" = claude), run as the agent, in
// its home. Else why there is none.
func (c Config) AgentProfile(name, director string) (Profile, error) {
	a, ok := c.Agents[name]
	if !ok {
		return Profile{}, fmt.Errorf("no agents.%s", name)
	}
	if _, ok := c.Profiles[name]; ok {
		return Profile{}, fmt.Errorf("profiles.%s is the config's own", name)
	}
	director = cmp.Or(director, "claude")
	p, ok := c.Profiles[director]
	switch {
	case !ok:
		return Profile{}, fmt.Errorf("its director, %s, is no profile", director)
	case p.Harness != "claude-code":
		return Profile{}, fmt.Errorf("its director, %s, does not run Claude Code", director)
	case p.Arch != "" || p.Agent != "":
		return Profile{}, fmt.Errorf("its director, %s, runs as another agent", director)
	}
	p.Args, p.Env = slices.Clone(p.Args), maps.Clone(p.Env)
	p.Agent, p.Folder = name, a.Home
	return p, nil
}

// WithAgents is c with the profile AgentProfile gives each named agent
// that has one; directors names each one's director, from its charge. An
// agent missing from it, such as one whose charge does not read, gets none.
func (c Config) WithAgents(directors map[string]string) Config {
	var ps map[string]Profile
	for _, name := range slices.Sorted(maps.Keys(c.Agents)) {
		d, ok := directors[name]
		if !ok {
			continue
		}
		p, err := c.AgentProfile(name, d)
		if err != nil {
			continue
		}
		if ps == nil {
			ps = maps.Clone(c.Profiles)
		}
		ps[name] = p
	}
	if ps != nil {
		c.Profiles = ps
	}
	return c
}

// Profile is a named launch recipe.
type Profile struct {
	Harness        string            `toml:"harness"`
	Command        string            `toml:"command"`
	Model          string            `toml:"model"`
	Effort         string            `toml:"effort"`
	PermissionMode string            `toml:"permission_mode"`
	Args           []string          `toml:"args"`
	Env            map[string]string `toml:"env"`
	Task           string            `toml:"task"`   // how a generic agent gets its task: arg | paste; "" = arg
	Local          *LocalModel       `toml:"local"`  // the agent runs on a model of a local runtime
	Cost           string            `toml:"cost"`   // what the + list says it costs, such as "free, 50 requests a day"; "" = Irie's own reading
	Skills         *bool             `toml:"skills"` // false leaves Irie's skills out of this profile's sessions; unset = they go in
	Arch           string            `toml:"arch"`   // the arch agent the session runs as, such as mikael (DESIGN §4.11); "" = none
	Agent          string            `toml:"agent"`  // the named agent of the user's the session runs as, one of agents (DESIGN §4.25); "" = none
	Skill          string            `toml:"skill"`  // the skill of Irie's its sessions start on, such as chaos: the task goes to /irie:<skill> (DESIGN §4.19); "" = none
	// Folder is where the profile's sessions run, in place, when a task
	// names no place of its own: an agent of your own, whose CLAUDE.md,
	// skills and records live in that folder (DESIGN §4.2). It is a /…
	// or ~/… path. "" = a scratch folder, as for any task.
	Folder string `toml:"folder"`
	// FallbackModel is the model a session of the profile switches to, in
	// place, when its own model's usage limit stops a turn, such as a Fable
	// limit, as /model would; while that limit holds, new sessions start on
	// it (DESIGN §6.4). "" = none: the session waits for the limit to reset.
	FallbackModel string `toml:"fallback_model"`
	// SDK runs the session on the Agent SDK: Irie's own pane program drives
	// `claude -p`, instead of Claude Code's terminal app (DESIGN §3.5). It is
	// for an API key whose credits cover the Agent SDK but not Claude Code,
	// such as a Claude plan's monthly API credits.
	SDK bool `toml:"sdk"`
}

// TakesSkills reports whether the profile's sessions get Irie's skills.
func (p Profile) TakesSkills() bool { return p.Skills == nil || *p.Skills }

// LocalModel is how a profile runs on a local model (DESIGN §6.1). With no
// model of its own, the profile runs the one `irie setup local` chose.
type LocalModel struct {
	Runtime    string `toml:"runtime"`     // ollama | llama-server
	MinContext int    `toml:"min_context"` // a spawn is refused below this context, in tokens
	Enforce    bool   `toml:"enforce"`     // false: spawn anyway, with a warning, when the context or memory is short
	// Peer is a peer whose llama-server runs the model (DESIGN §6.5): the
	// agent runs here and reaches it through an ssh tunnel, so this
	// machine holds none of the model. "" = this machine's own server.
	Peer string `toml:"peer"`
}

// DefaultMinContext is Ollama's guidance for coding agents: 64k tokens.
const DefaultMinContext = 65536

// Runtimes are the servers a local profile may run on (DESIGN §6.1, §6.5).
var Runtimes = []string{"ollama", "llama-server"}

// Local is the Ollama server local profiles run on (DESIGN §6.3): Irie's
// own, which it runs in its tmux server with the settings below, or one the
// user runs at url.
type Local struct {
	// Here is whether Irie loads models on this computer. False keeps its
	// own servers stopped and every model off it (here.go, DESIGN §6.3).
	Here      bool              `toml:"here"`
	Ollama    string            `toml:"ollama"`     // the ollama binary; "" = PATH, then the usual install places
	URL       string            `toml:"url"`        // a server you run instead, such as "http://127.0.0.1:11434"; "" = Irie runs its own
	Port      int               `toml:"port"`       // Irie's own server listens on 127.0.0.1 at this port
	Context   int               `toml:"context"`    // its context length in tokens (OLLAMA_CONTEXT_LENGTH)
	KVCache   string            `toml:"kv_cache"`   // its context cache type (OLLAMA_KV_CACHE_TYPE): f16, q8_0 or q4_0
	MemoryGiB int               `toml:"memory_gib"` // the most memory local models may take; 0 = two thirds of the machine's
	Env       map[string]string `toml:"env"`        // more settings for its server, such as OLLAMA_MODELS

	// Irie's own llama-server, for profiles with runtime = "llama-server"
	// (DESIGN §6.5). It takes local.context and local.kv_cache too.
	LlamaServer string   `toml:"llama_server"` // the llama-server binary, any llama.cpp build; "" = PATH, then Homebrew's
	LlamaPort   int      `toml:"llama_port"`   // it listens on 127.0.0.1 at this port
	LlamaArgs   []string `toml:"llama_args"`   // more arguments for it, such as a build's own
	LlamaSlots  int      `toml:"llama_slots"`  // how many sessions it serves at once, each with local.context of its own
	Models      string   `toml:"models"`       // a folder of GGUF files it may run besides Ollama's models; "" = $XDG_DATA_HOME/irie/models
}

// MaxLlamaSlots is the most sessions Irie's llama-server serves at once.
const MaxLlamaSlots = 16

// KV cache types Ollama offers (DESIGN §6.3).
var KVCaches = []string{"f16", "q8_0", "q4_0"}

// Usage is how Irie learns what a session costs (DESIGN §6.3).
type Usage struct {
	// StatusLine makes Irie the status line of Claude Code sessions, to read
	// their cost, context and plan use. Irie runs the user's own status
	// line and shows what it prints.
	StatusLine bool `toml:"status_line"`
	// Rebuilds is the prompt-cache meter (DESIGN §6.3): it counts each
	// session's requests that wrote its context into the cache again
	// instead of reading it, with what they cost at list price and what
	// woke the session, and says what waking a cold session costs.
	Rebuilds bool `toml:"rebuilds"`
	// RebuildCard is how many dollars a session's rebuilds must cost in a
	// day for its card to say how often it woke cold that day; 0 = from
	// the first.
	RebuildCard float64 `toml:"rebuild_card"`
	// WakeMost is what a nudge is worth, in dollars at list price: the
	// trod bot and the jot dog leave a session whose cache has run out be
	// when waking it would cost more, and the trod bot leaves what it froze
	// frozen; 0 = no limit.
	WakeMost float64 `toml:"wake_most"`
}

// Lock is the agent locks (DESIGN §4.21): the core writes each session's
// setup as its agent starts, and a check asks OSV.dev about the harness
// and package versions the locks name, only when asked.
type Lock struct {
	// Check is whether the core asks OSV.dev itself: LockCheckOff, only
	// when you ask (irie lock --check), or LockCheckDaily, once a day.
	Check string `toml:"check"`
	// OSV is the address of the OSV API a check asks, such as a mirror of
	// your own.
	OSV string `toml:"osv"`
}

// The values lock.check takes.
const (
	LockCheckOff   = "off"
	LockCheckDaily = "daily"
)

// LockChecks are the values lock.check takes.
var LockChecks = []string{LockCheckOff, LockCheckDaily}

// Dog is the jot dog (DESIGN §4.8): it sees each task you jot down through
// until its work has landed. When a jot's turn ends with work left in its
// own worktree, uncommitted or not yet in its repo's land branch, it sends
// the agent back to finish, a few times at most between two of your
// prompts, and the jot's row says what is left.
type Dog struct {
	Watch  bool              `toml:"watch"`  // check a jot's own worktree when its turn ends, and show what is left
	Nudges int               `toml:"nudges"` // how often it sends one jot back to finish between two of your prompts; 0 = never
	Land   map[string]string `toml:"land"`   // by repo (alias, folder name or path), the branch its work must reach, such as live
}

// Trod is the trod bot (DESIGN §4.10): while you are away at night, it
// keeps your sessions going until their tasks are through. An agent that
// asks you something is told to decide itself; a turn an API error
// stopped, a jot that is not through, and a usage limit that reset without
// the session carrying on are sent on again; and the Mac stays awake while
// any of them has work left. Every agent it sends on is told your rules
// and guidelines. It keeps within the plan: past max_plan_use it sends
// nothing on, and past it in the week's window it freezes what would
// still spend the week's allotment. With pace, the week's most is the day
// line instead: an even share of max_plan_use for each day of the plan's
// week so far, so that two busy days can't take the whole week.
type Trod struct {
	On         bool          `toml:"on"`           // work the shift every night, from start to end
	Start      string        `toml:"start"`        // when it starts, in local time, such as "23:00"
	End        string        `toml:"end"`          // when it ends; the same as start means around the clock
	Away       time.Duration `toml:"away"`         // how long the Mac must have had no keyboard or mouse input before it steps in; 0 = at once
	Questions  bool          `toml:"questions"`    // tell an agent that asks you something to decide itself
	Nudges     int           `toml:"nudges"`       // how often it may send one session on in a night
	Retry      time.Duration `toml:"retry"`        // how long a stopped session waits before it is sent on again
	Within     time.Duration `toml:"within"`       // it sends on only sessions that stopped this recently; 0 = however long ago
	MaxWorking int           `toml:"max_working"`  // it sends a session on only while fewer than this many work; 0 = no limit
	MaxPlanUse float64       `toml:"max_plan_use"` // percent: past this in either of the plan's windows it sends nothing on, and past it in the week's it freezes what still spends
	Pace       bool          `toml:"pace"`         // keep the week to a day line: each day of the plan's week may take max_plan_use/7 more, and what a day leaves carries on
	KeepAwake  bool          `toml:"keep_awake"`   // keep the Mac from sleeping while sessions have work left
	Rules      []string      `toml:"rules"`        // what every agent it sends on must, or must not, do
	Guidelines []string      `toml:"guidelines"`   // how those agents decide while you are away
}

// TrodRules are the trod bot's rules until you write your own: nothing
// leaves the machine, nothing that was there is lost, and nothing costs
// money.
func TrodRules() []string {
	return []string{
		"Don't push, publish or send anything off this machine: no git push, releases, posts, emails or messages.",
		"Don't delete or overwrite what you didn't make, and never rewrite git history.",
		"Don't spend money, sign up for anything, or change accounts, plans, keys or settings outside your task; never buy usage credits or turn on extra usage.",
	}
}

// TrodGuidelines are the trod bot's guidelines until you write your
// own.
func TrodGuidelines() []string {
	return []string{
		"When you have to choose, take the option you would recommend, and say in your last message which you took and why.",
		"Finish the task you were given; note new ideas and extra work for the morning instead of starting them.",
		"If a lock, an install or another session holds you up, wait a few minutes and try again before you stop.",
		"Commit and land your work the way the repo's AGENTS.md or CLAUDE.md says.",
	}
}

// Shift is the trod bot that t falls in, or else the last one before t:
// when it started and when it ends, and whether t is in it. With the same
// start and end, the shift goes around the clock, a day at a time from its
// start. Times are t's location's, so a shift keeps its hours across a
// change of clocks.
func (n Trod) Shift(t time.Time) (from, to time.Time, in bool) {
	sh, sm, _ := clockTime(n.Start)
	eh, em, _ := clockTime(n.End)
	at := func(day time.Time, h, m int) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, t.Location())
	}
	from = at(t, sh, sm)
	if from.After(t) {
		from = at(t.AddDate(0, 0, -1), sh, sm)
	}
	to = at(from, eh, em)
	if !to.After(from) {
		to = at(from.AddDate(0, 0, 1), eh, em)
	}
	return from, to, t.Before(to)
}

// clockTime reads a time of day such as "23:00" or "7:30".
func clockTime(s string) (h, m int, ok bool) {
	g := clockPattern.FindStringSubmatch(s)
	if g == nil {
		return 0, 0, false
	}
	h, _ = strconv.Atoi(g[1])
	m, _ = strconv.Atoi(g[2])
	return h, m, true
}

var clockPattern = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):([0-5][0-9])$`)

// Most rules and guidelines the trod bot takes, which go into every
// message it sends; most preferences, which go into what every session is
// told as it starts and must leave room there for the delegation note and
// a queued note within the 10,000 characters Claude Code passes on whole;
// and the longest any of them may be.
const (
	maxTrodLines   = 20
	maxPreferences = 15
	maxLine        = 400
)

// The most lines of good arch.mikael.good takes: they go to every session
// Mikael is with.
const maxGoodLines = 20

// checkLines checks a list of one-line settings, such as trod.rules: at
// most `most` of them, each one line, not empty and at most maxLine long.
func checkLines(bad func(string, ...any), key string, lines []string, most int, why string) {
	if len(lines) > most {
		bad("%s: at most %d, as each goes into %s", key, most, why)
	}
	for i, l := range lines {
		switch {
		case strings.TrimSpace(l) == "":
			bad("%s[%d]: is empty", key, i)
		case strings.ContainsAny(l, "\r\n"):
			bad("%s[%d]: must be one line", key, i)
		case utf8.RuneCountInString(l) > maxLine:
			bad("%s[%d]: must be at most %d characters", key, i, maxLine)
		}
	}
}

// Learn is what helps the person at the keyboard learn while their agents
// work (docs/proposals/learning.md).
type Learn struct {
	// Tutor is how Claude Code sessions work with you: off; explain, in
	// Claude Code's Explanatory output style, which adds notes on why it
	// made its choices; or teach, in its Learning style, which also leaves
	// small parts for you to write. +explain and +teach set it for one task.
	Tutor string `toml:"tutor"`
	// Visual gives a tutor mode pictures where a picture helps.
	Visual bool `toml:"visual"`
	// Pictures says who draws them: agent, the agent itself, as small
	// diagrams in its replies, which the Mac app's conversation view
	// renders and which cost tokens; or tile, the Teach tile, on a local
	// model, for what the person asks to have explained, which costs none,
	// so the agent is told to draw none.
	Pictures string `toml:"pictures"`
	// Library is the folder the Teach tile keeps its explanations in, as
	// files to read and reuse, a folder in it for each project
	// (internal/explained): ~ is the home folder, and "off" keeps none.
	Library   string            `toml:"library"`
	AgentTips bool              `toml:"agent_tips"` // Irie's tips under Claude Code's spinner
	Links     map[string]string `toml:"links"`      // your own learning resources, by title, first in the Help menu's list
}

// Alerts is how macOS shows its own notices about the work done here
// (DESIGN §4.11, Raphael), which System Settings › Notifications does not
// list, so it can't change their style: "" leaves macOS's own, banners go
// by themselves after a few seconds into Notification Center, and alerts
// stay on screen until they are closed. The core puts the chosen style back
// whenever macOS's differs, as it starts and as the setting changes.
type Alerts struct {
	// Background is Login Items' "Background Items Added", which comes each
	// time a program is set to start by itself.
	Background string `toml:"background"`
	// Privacy is Privacy & Security's notices, such as that an app was
	// kept from changing other apps.
	Privacy string `toml:"privacy"`
}

// The styles alerts.* may name.
const (
	AlertsAsMacOS  = ""
	AlertsBanners  = "banners"
	AlertsAlerts   = "alerts"
	alertsStyleErr = "must be banners, alerts or \"\" to leave macOS's own"
)

// Who draws a tutor mode's pictures (learn.pictures).
const (
	PicturesAgent = "agent"
	PicturesTile  = "tile"
)

// DefaultLibrary is where the Teach tile keeps its explanations unless
// learn.library says otherwise: among the person's documents, to read and
// reuse.
const DefaultLibrary = "~/Documents/" + brand.Name + "/Explained"

// Tutor modes (learn.tutor), which are also the words +explain and +teach.
const (
	TutorOff     = "off"
	TutorExplain = "explain"
	TutorTeach   = "teach"
)

// TutorModes are the values of learn.tutor.
var TutorModes = []string{TutorOff, TutorExplain, TutorTeach}

// Repos is where an @name finds its repo: aliases first, then the git repos
// two levels under the roots.
type Repos struct {
	Roots   []string          `toml:"roots"`   // absolute or ~ paths
	Aliases map[string]string `toml:"aliases"` // name → absolute or ~ path
}

// Worktree is how an @repo task gets its own checkout.
type Worktree struct {
	Root         string   `toml:"root"` // "" = $XDG_DATA_HOME/irie/worktrees
	Base         string   `toml:"base"` // what a new branch starts from; "" for the repo's dog.land branch when it has one, else HEAD
	BranchPrefix string   `toml:"branch_prefix"`
	Copy         []string `toml:"copy"` // untracked files copied in, besides those of the repo's .worktreeinclude
	Submodules   bool     `toml:"submodules"`
	// Drop removes a closed session's worktree once its branch is in its
	// repo's land branch (dog.land) and nothing else is in it or runs in
	// it, keeping the branch; reopen adds the worktree back (DESIGN §4.5).
	Drop bool `toml:"drop"`
}

type Tmux struct {
	Path   string `toml:"path"`   // "" = PATH, then the usual install dirs
	Socket string `toml:"socket"` // tmux -L name
}

type Journal struct {
	KeepDays  int    `toml:"keep_days"`
	ToolInput string `toml:"tool_input"` // summary | none
}

// Context is the context store, where each session's conversation is kept
// in git, a commit per turn (DESIGN §4.13).
type Context struct {
	// KeepDays is how long a closed session's context stays once its newest
	// turn is that many days old; 0 keeps every context for good.
	KeepDays int `toml:"keep_days"`
}

// Hold is how long a paused agent may be held. Hook timeouts are set above
// it, so a harness never lets a held call through on its own.
type Hold struct {
	Max time.Duration `toml:"max"`
}

// Harnesses lists the harness ids this version can launch.
var Harnesses = []string{"claude-code", "generic"}

// How a generic agent gets its task (profile.task).
const (
	TaskArg   = "arg"   // as its last argument
	TaskPaste = "paste" // pasted into its terminal once it runs, then Enter
)

// Default returns the built-in config. A task with no profile goes to auto,
// which runs it on the profile with the lowest cost per success: hard work
// on claude, Opus 5.5 on max effort in auto mode; ordinary work on sonnet,
// Sonnet 5.5 on medium effort; small work on haiku, Haiku 5.5, or on local,
// Claude Code on a model of Irie's own Ollama server, which costs no tokens
// but takes the machine's memory (DESIGN §6.4).
func Default() Config {
	return Config{
		UI: UI{SidebarWidth: 34, FocusKey: "C-]", FlipKey: `C-\`, View: "conversation", MaxSubRows: 6, RedOnDone: false, Ghostty: "auto", HelperStyle: "browser", Theme: "rosewater", FreezeDog: 10 * time.Second, NewTabs: "last", Bar: brand.Bar, TerminalLinks: "rolodex"},
		Spawn: Spawn{
			DefaultProfile: Auto,
			ReadyTimeout:   30 * time.Second,
			HideTmux:       true,
			CloseDelay:     30 * time.Second,
			ShellAfterExit: true,
			Teammates:      "off",
			FollowUpWindow: 2 * time.Minute,
			FollowUpDelay:  8 * time.Second,
			Preferences:    Preferences(),
		},
		Profiles: map[string]Profile{
			"claude": {
				Harness:        "claude-code",
				Command:        "claude",
				Model:          "claude-opus-5-5",
				Effort:         "max",
				PermissionMode: "auto",
				Args:           []string{},
				Env:            map[string]string{},
			},
			"sonnet": {
				Harness:        "claude-code",
				Command:        "claude",
				Model:          "claude-sonnet-5-5",
				Effort:         "medium",
				PermissionMode: "auto",
				Args:           []string{},
				Env:            map[string]string{},
			},
			"haiku": {
				Harness:        "claude-code",
				Command:        "claude",
				Model:          "claude-haiku-5-5",
				PermissionMode: "auto",
				Args:           []string{},
				Env:            map[string]string{},
			},
			"local": {
				Harness: "claude-code",
				Command: "claude",
				Args:    []string{},
				Env:     map[string]string{},
				Local:   &LocalModel{Runtime: "ollama", MinContext: DefaultMinContext, Enforce: true},
			},
			"big": {
				Harness: "claude-code",
				Command: "claude",
				Args:    []string{},
				Env:     map[string]string{},
				Local:   &LocalModel{Runtime: "llama-server", MinContext: DefaultMinContext, Enforce: true},
			},
			"mikael": {
				Harness:        "claude-code",
				Command:        "claude",
				Model:          "claude-opus-5-5",
				Effort:         "high",
				PermissionMode: "auto",
				Args:           []string{},
				Env:            map[string]string{},
				Arch:           "mikael",
			},
			// Raguel's council: a session that runs as him reads the tally
			// and drafts the plans (DESIGN §4.11).
			"raguel": {
				Harness:        "claude-code",
				Command:        "claude",
				Model:          "claude-opus-5-5",
				Effort:         "high",
				PermissionMode: "auto",
				Args:           []string{},
				Env:            map[string]string{},
				Arch:           "raguel",
			},
			// The chaos monkey: it tries to break what the task names, in a
			// copy of its own, and reports what broke (DESIGN §4.19).
			"chaos": {
				Harness:        "claude-code",
				Command:        "claude",
				Model:          "claude-opus-5-5",
				Effort:         "high",
				PermissionMode: "auto",
				Args:           []string{},
				Env:            map[string]string{},
				Skill:          "chaos",
			},
		},
		Local: Local{Here: true, Port: 11435, Context: DefaultMinContext, KVCache: "q8_0", Env: map[string]string{}, LlamaPort: 11436, LlamaArgs: []string{}, LlamaSlots: 1},
		Route: DefaultRoute(),
		Bench: Bench{Runs: 3, Judge: "claude", Pass: 70, Timeout: time.Hour, Rules: 30, Close: true},
		Repos: Repos{Roots: []string{}, Aliases: map[string]string{}},
		Worktree: Worktree{
			Base:         "",
			BranchPrefix: brand.Slug + "/",
			Copy:         []string{".claude/settings.local.json", "CLAUDE.local.md"},
			Submodules:   true,
			Drop:         true,
		},
		Tmux:    Tmux{Socket: brand.Slug},
		Journal: Journal{KeepDays: 30, ToolInput: "summary"},
		Context: Context{KeepDays: 30},
		Hold:    Hold{Max: 24 * time.Hour},
		Usage:   Usage{StatusLine: true, Rebuilds: true, RebuildCard: 1, WakeMost: 4},
		Lock:    Lock{Check: LockCheckOff, OSV: "https://api.osv.dev"},
		Skills:  Skills{Enabled: true, Disabled: []string{}},
		Dog:     Dog{Watch: true, Nudges: 2, Land: map[string]string{}},
		Env:     Env{Capture: "login-shell"},
		Trod: Trod{
			Start: "23:00", End: "07:00", Away: 15 * time.Minute, Questions: true, Nudges: 8,
			Retry: 15 * time.Minute, Within: 24 * time.Hour, MaxWorking: 4, MaxPlanUse: 90, KeepAwake: true,
			Rules: TrodRules(), Guidelines: TrodGuidelines(),
		},
		Lid: Lid{Awake: LidWork, Grace: 2 * time.Minute, Battery: 10},
		Arch: Arch{
			Mikael:  Mikael{On: true, Door: true, Good: []string{}},
			Gabriel: Gabriel{On: true, Outside: true, Away: 5 * time.Minute, Word: 10 * time.Minute, Heavy: 50, Spare: GabrielSpare(), Boost: time.Hour, Guard: true, Tune: true},
			Raphael: Raphael{On: true, Core: 2 * time.Minute, Every: 6 * time.Hour, Known: []string{}, Rest: true, Lessons: true},
			Raguel:  Raguel{On: true, Plans: 5},
		},
		Remote:   Remote{Port: DefaultRemotePort},
		Place:    Place{Mode: PlaceLocal, HeadroomCPUs: 2, HeadroomGiB: 2},
		Learn:    Learn{Tutor: TutorOff, Visual: true, Pictures: PicturesAgent, Library: DefaultLibrary, AgentTips: true, Links: map[string]string{}},
		Browser:  Browser{Connector: "off", Headless: true, Idle: BrowserIdle, Search: BrowserSearch},
		Anon:     Anon{Route: AnonMullvad, Countries: []string{}, Owned: true, Search: true, SearchPort: 8888, SearchRoute: AnonMullvad, Browser: true, TorPort: 9150},
		Mail:     defaultMail(),
		Yoink:    defaultYoink(),
		Chat:     defaultChat(),
		Obsidian: defaultObsidian(),
		Jammin:   defaultJammin(),
		Variorum: Variorum{Tab: true},
		VPN:      VPN{On: brand.VPNs != "", Provider: VPNOffered()[0], Server: brand.VPNServer},
		Plugins:  Plugins{VPN: true, Privacy: true, Writing: true, Mail: true, Bitwarden: true, Terms: true, Extension: true, Chat: true, Obsidian: true, Jammin: true, Manifests: map[string]bool{}},
	}
}

// DefaultRoute is where routing starts (DESIGN §6.4). The accuracies are
// guesses, which the user's own outcomes replace; with the floor at 85%
// they keep hard work on claude, and a local model, at 60%, takes small
// work. The costs follow Anthropic's list prices: Sonnet 5.5 costs half as
// much as Opus 5.5 per token and spends fewer thinking tokens at medium
// effort than at max, and Haiku 5.5 costs a fortieth. A local model costs
// no tokens.
func DefaultRoute() Route {
	return Route{
		Profiles:         []string{"local", "haiku", "sonnet", "claude"},
		MinAccuracy:      0.85,
		LocalMinAccuracy: 0.6,
		PriorWeight:      10,
		Pressure:         80,
		Failover:         true,
		Delegate:         true,
		DelegateMode:     "acceptEdits",
		Accuracy: map[string]map[string]float64{
			"local":  {route.Small: 0.85, route.Medium: 0.40, route.Hard: 0.05},
			"haiku":  {route.Small: 0.92, route.Medium: 0.70, route.Hard: 0.30},
			"sonnet": {route.Small: 0.96, route.Medium: 0.88, route.Hard: 0.65},
			"claude": {route.Small: 0.98, route.Medium: 0.94, route.Hard: 0.90},
		},
		Cost: map[string]float64{"local": 0, "haiku": 0.02, "sonnet": 0.25, "claude": 1},
		Words: route.Words{
			Small:  slices.Clone(route.DefaultWords.Small),
			Medium: slices.Clone(route.DefaultWords.Medium),
			Hard:   slices.Clone(route.DefaultWords.Hard),
		},
		// The user's own Ollama, at its usual address: Irie's own server
		// holds one model, which an embedding would push out. Its cosines
		// run from about 0.7 up, so 0.75 hands only tasks unlike every
		// labelled one to the words.
		Embed: RouteEmbed{Model: "embeddinggemma-2:270m", URL: "http://127.0.0.1:11434", Near: 0.75},
	}
}

// fillRoute puts back the default priors a file leaves out: a table that
// names one profile, or one class, keeps the others.
func fillRoute(r *Route) {
	d := DefaultRoute()
	if r.Accuracy == nil {
		r.Accuracy = map[string]map[string]float64{}
	}
	for p, classes := range d.Accuracy {
		if r.Accuracy[p] == nil {
			r.Accuracy[p] = classes
			continue
		}
		for class, v := range classes {
			if _, ok := r.Accuracy[p][class]; !ok {
				r.Accuracy[p][class] = v
			}
		}
	}
	if r.Cost == nil {
		r.Cost = map[string]float64{}
	}
	for p, v := range d.Cost {
		if _, ok := r.Cost[p]; !ok {
			r.Cost[p] = v
		}
	}
	if r.Profiles == nil {
		r.Profiles = []string{}
	}
}

// Load reads the config file at path over the defaults. A missing file gives
// the defaults.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Default(), err
	}
	return Parse(data, path)
}

// Parse reads a config file's contents over the defaults; path names the
// file in errors.
func Parse(data []byte, path string) (Config, error) {
	c := Default()

	// Sections decode over the defaults. Profiles decode one by one, so a file
	// that sets only profiles.claude.model keeps that profile's other defaults.
	file := struct {
		UI        *UI                       `toml:"ui"`
		Spawn     *Spawn                    `toml:"spawn"`
		Profiles  map[string]toml.Primitive `toml:"profiles"`
		Local     *Local                    `toml:"local"`
		Route     *Route                    `toml:"route"`
		Bench     *Bench                    `toml:"bench"`
		Repos     *Repos                    `toml:"repos"`
		Worktree  *Worktree                 `toml:"worktree"`
		Tmux      *Tmux                     `toml:"tmux"`
		Journal   *Journal                  `toml:"journal"`
		Context   *Context                  `toml:"context"`
		Hold      *Hold                     `toml:"hold"`
		Usage     *Usage                    `toml:"usage"`
		Lock      *Lock                     `toml:"lock"`
		Skills    *Skills                   `toml:"skills"`
		Dog       *Dog                      `toml:"dog"`
		Trod      *Trod                     `toml:"trod"`
		Lid       *Lid                      `toml:"lid"`
		Arch      *Arch                     `toml:"arch"`
		Remote    *Remote                   `toml:"remote"`
		Place     *Place                    `toml:"place"`
		Peers     map[string]Peer           `toml:"peers"`
		Agents    map[string]Agent          `toml:"agents"`
		Env       *Env                      `toml:"env"`
		Learn     *Learn                    `toml:"learn"`
		Alerts    *Alerts                   `toml:"alerts"`
		VPN       *VPN                      `toml:"vpn"`
		Browser   *Browser                  `toml:"browser"`
		Anon      *Anon                     `toml:"anon"`
		Markets   *Markets                  `toml:"markets"`
		Variorum  *Variorum                 `toml:"variorum"`
		Mail      *Mail                     `toml:"mail"`
		Extension *Extension                `toml:"extension"`
		Yoink     *Yoink                    `toml:"yoink"`
		Chat      *Chat                     `toml:"chat"`
		Obsidian  *Obsidian                 `toml:"obsidian"`
		Jammin    *Jammin                   `toml:"jammin"`
		Plugins   *Plugins                  `toml:"plugins"`

		Materialize *Materialize `toml:"materialize"`
	}{Materialize: &c.Materialize, Plugins: &c.Plugins, Markets: &c.Markets, Variorum: &c.Variorum, Mail: &c.Mail, Extension: &c.Extension, Yoink: &c.Yoink, Chat: &c.Chat, Obsidian: &c.Obsidian, Jammin: &c.Jammin, Browser: &c.Browser, Anon: &c.Anon, UI: &c.UI, Spawn: &c.Spawn, Local: &c.Local, Route: &c.Route, Bench: &c.Bench, Repos: &c.Repos, Worktree: &c.Worktree, Tmux: &c.Tmux, Journal: &c.Journal, Context: &c.Context, Hold: &c.Hold, Usage: &c.Usage, Lock: &c.Lock, Skills: &c.Skills, Dog: &c.Dog, Trod: &c.Trod, Lid: &c.Lid, Arch: &c.Arch, Remote: &c.Remote, Place: &c.Place, Env: &c.Env, VPN: &c.VPN, Learn: &c.Learn, Alerts: &c.Alerts}
	md, err := toml.Decode(string(data), &file)
	if err != nil {
		return c, fmt.Errorf("config %s: %w", path, err)
	}
	if file.Peers != nil {
		c.Peers = file.Peers
	}
	if file.Agents != nil {
		c.Agents = file.Agents
	}
	// The VPN was the privacy plugin's until 2026-11-14 (DESIGN §4.18): a
	// file that turned that plugin off, and says nothing of the VPN's own,
	// keeps the VPN off too.
	if md.IsDefined("plugins", "privacy") && !c.Plugins.Privacy && !md.IsDefined("plugins", "vpn") {
		c.Plugins.VPN = false
	}
	for _, name := range slices.Sorted(maps.Keys(file.Profiles)) {
		p, ok := c.Profiles[name]
		if !ok {
			p = Profile{Harness: "claude-code"}
		}
		p.Args = slices.Clone(p.Args)
		p.Env = maps.Clone(p.Env)
		// A local table decodes over its defaults, so it may name only its
		// runtime.
		switch {
		case p.Local != nil:
			l := *p.Local
			p.Local = &l
		case md.IsDefined("profiles", name, "local"):
			p.Local = &LocalModel{MinContext: DefaultMinContext, Enforce: true}
		}
		if err := md.PrimitiveDecode(file.Profiles[name], &p); err != nil {
			return c, fmt.Errorf("config %s: profiles.%s: %w", path, name, err)
		}
		if p.Args == nil {
			p.Args = []string{}
		}
		if p.Env == nil {
			p.Env = map[string]string{}
		}
		c.Profiles[name] = p
	}
	if c.Repos.Roots == nil {
		c.Repos.Roots = []string{}
	}
	if c.Repos.Aliases == nil {
		c.Repos.Aliases = map[string]string{}
	}
	if c.Worktree.Copy == nil {
		c.Worktree.Copy = []string{}
	}
	if c.Local.Env == nil {
		c.Local.Env = map[string]string{}
	}
	if c.Dog.Land == nil {
		c.Dog.Land = map[string]string{}
	}
	if c.Learn.Links == nil {
		c.Learn.Links = map[string]string{}
	}
	if c.Skills.Disabled == nil {
		c.Skills.Disabled = []string{}
	}
	if c.Trod.Rules == nil {
		c.Trod.Rules = []string{}
	}
	if c.Trod.Guidelines == nil {
		c.Trod.Guidelines = []string{}
	}
	if c.Arch.Mikael.Good == nil {
		c.Arch.Mikael.Good = []string{}
	}
	if c.Arch.Raphael.Known == nil {
		c.Arch.Raphael.Known = []string{}
	}
	if c.Arch.Gabriel.Spare == nil {
		c.Arch.Gabriel.Spare = []string{}
	}
	if c.Plugins.Manifests == nil {
		c.Plugins.Manifests = map[string]bool{}
	}
	if c.Spawn.Preferences == nil {
		c.Spawn.Preferences = []string{}
	}
	if c.Mail.Accounts == nil {
		c.Mail.Accounts = map[string]MailAccount{}
	}
	fillRoute(&c.Route)
	if keys := md.Undecoded(); len(keys) > 0 {
		names := make([]string, len(keys))
		for i, k := range keys {
			names[i] = fmt.Sprintf("%q", k.String())
		}
		return c, fmt.Errorf("config %s: unknown key %s", path, strings.Join(names, ", "))
	}
	if err := c.Validate(); err != nil {
		return c, fmt.Errorf("config %s: %w", path, err)
	}
	return c, nil
}

// agentName is the shape of a named agent's name: a Claude Code agent's
// name, a profile's and a night job's (internal/sleep) at once.
var agentName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// plusWords are the + words that are not profiles (DESIGN §4.2), which no
// named agent may take.
var plusWords = []string{"auto", TutorExplain, TutorTeach, "anon", "tor"}

// passesAgent says whether args pass Claude Code's --agent or --agents,
// which a profile that runs as an agent leaves to Irie.
func passesAgent(args []string) bool {
	return slices.ContainsFunc(args, func(a string) bool {
		return a == "--agent" || a == "--agents" || strings.HasPrefix(a, "--agent=") || strings.HasPrefix(a, "--agents=")
	})
}

var (
	socketName  = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	tmuxKey     = regexp.MustCompile(`^[!-~]+$`) // printable, no spaces
	repoName    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	branchChars = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)
	skillName   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`) // the Agent Skills spec's names
	// paneID is a plugin pane's id: a manifest's name, a dot and its
	// [panes.<id>] table's (internal/plugins).
	paneID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*\.[a-z0-9]+(-[a-z0-9]+)*$`)
)

// hasPrior reports whether a route profile has an accuracy for every class
// and a cost.
func hasPrior(r Route, p string) bool {
	if _, ok := r.Cost[p]; !ok {
		return false
	}
	for _, class := range route.Classes {
		if _, ok := r.Accuracy[p][class]; !ok {
			return false
		}
	}
	return true
}

// pathLike reports whether p is an absolute path or a ~ path.
func pathLike(p string) bool { return filepath.IsAbs(p) || p == "~" || strings.HasPrefix(p, "~/") }

// branchPrefix reports whether p can start a git branch name: the safe part
// of git's ref rules, so that a name it builds never reads as an option or
// a range.
func branchPrefix(p string) bool {
	if p == "" {
		return true
	}
	if !branchChars.MatchString(p) || strings.Contains(p, "..") || strings.Contains(p, "//") || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "-") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// inRepo reports whether p is a path inside a repo: relative, and never
// climbing out of it.
func inRepo(p string) bool {
	clean := filepath.Clean(p)
	return p != "" && clean != "." && !filepath.IsAbs(p) && !slices.Contains(strings.Split(filepath.ToSlash(clean), "/"), "..")
}

// Validate checks values that decode but make no sense.
func (c Config) Validate() error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if c.UI.SidebarWidth < 10 {
		bad("ui.sidebar_width = %d: must be at least 10", c.UI.SidebarWidth)
	}
	if !tmuxKey.MatchString(c.UI.FocusKey) || strings.ContainsAny(c.UI.FocusKey, `'"#`) {
		bad("ui.focus_key = %q: must be a tmux key name such as C-]", c.UI.FocusKey)
	}
	if c.UI.FlipKey != "" && (!tmuxKey.MatchString(c.UI.FlipKey) || strings.ContainsAny(c.UI.FlipKey, `'"#`) || c.UI.FlipKey == c.UI.FocusKey) {
		bad("ui.flip_key = %q: must be a tmux key name such as C-\\, other than ui.focus_key, or empty for none", c.UI.FlipKey)
	}
	if c.UI.View != "conversation" && c.UI.View != "terminal" {
		bad("ui.view = %q: must be conversation or terminal", c.UI.View)
	}
	if c.UI.MaxSubRows < 0 {
		bad("ui.max_sub_rows = %d: must not be negative", c.UI.MaxSubRows)
	}
	if c.UI.Ghostty != "auto" && c.UI.Ghostty != "off" {
		bad("ui.ghostty = %q: must be auto or off", c.UI.Ghostty)
	}
	if !slices.Contains(TeammateModes, c.Spawn.Teammates) {
		bad("spawn.teammates = %q: must be panes or off", c.Spawn.Teammates)
	}
	if !slices.Contains(Bars, c.UI.Bar) {
		bad("ui.bar = %q: must be cheer or tips", c.UI.Bar)
	}
	if !slices.Contains(NewTabs, c.UI.NewTabs) {
		bad("ui.new_tabs = %q: must be last, first or next", c.UI.NewTabs)
	}
	if !slices.Contains(HelperStyles, c.UI.HelperStyle) {
		bad("ui.helper_style = %q: must be browser or terminal", c.UI.HelperStyle)
	}
	if !slices.Contains(TerminalLinks, c.UI.TerminalLinks) {
		bad("ui.terminal_links = %q: must be rolodex or browser", c.UI.TerminalLinks)
	}
	if !slices.Contains(Themes, c.UI.Theme) {
		bad("ui.theme = %q: must be one of %s", c.UI.Theme, strings.Join(Themes, ", "))
	}
	if c.UI.FreezeDog != 0 && c.UI.FreezeDog < MinFreezeDog {
		bad("ui.freeze_dog = %v: must be 0s, for never, or at least %v", c.UI.FreezeDog, MinFreezeDog)
	}
	// A named agent's profile is made of its director's at run time
	// (§4.25), so the file has no [profiles.NAME] for it; its name among
	// agents is as good as a profile of the config's.
	if _, ok := c.Profiles[c.Spawn.DefaultProfile]; !ok && c.Spawn.DefaultProfile != Auto {
		if _, isAgent := c.Agents[c.Spawn.DefaultProfile]; !isAgent {
			bad("spawn.default_profile = %q: no such profile or named agent, and not auto", c.Spawn.DefaultProfile)
		}
	}
	if _, ok := c.Profiles[Auto]; ok {
		bad("profiles.%s: auto is "+brand.Name+"'s router; give the profile another name", Auto)
	}
	for _, a := range [][2]string{{"alerts.background", c.Alerts.Background}, {"alerts.privacy", c.Alerts.Privacy}} {
		if v := a[1]; v != AlertsAsMacOS && v != AlertsBanners && v != AlertsAlerts {
			bad("%s = %q: "+alertsStyleErr, a[0], v)
		}
	}
	if c.Learn.Pictures != PicturesAgent && c.Learn.Pictures != PicturesTile {
		bad("learn.pictures = %q: must be agent or tile", c.Learn.Pictures)
	}
	if l := c.Learn.Library; l != "off" && !filepath.IsAbs(l) && !strings.HasPrefix(l, "~/") {
		bad("learn.library = %q: must be a folder, absolute or from ~/, or off", l)
	}
	if !slices.Contains(TutorModes, c.Learn.Tutor) {
		bad("learn.tutor = %q: must be off, explain or teach", c.Learn.Tutor)
	}
	for _, m := range []string{TutorExplain, TutorTeach} {
		if _, ok := c.Profiles[m]; ok {
			bad("profiles.%s: +%s is tutor mode's word; give the profile another name", m, m)
		}
	}
	for _, m := range []string{"anon", "tor"} {
		if _, ok := c.Profiles[m]; ok {
			bad("profiles.%s: +%s is anonymous research's word (§4.16); give the profile another name", m, m)
		}
	}
	var fronts []string
	for _, name := range slices.Sorted(maps.Keys(c.Agents)) {
		a := c.Agents[name]
		switch {
		case !agentName.MatchString(name):
			bad("agents.%s: a named agent's name is lower case letters, digits and hyphens, starting with a letter, at most 40", name)
		case slices.Contains(plusWords, name):
			bad("agents.%s: +%s is a word of %s's own; give the agent another name", name, name, brand.Name)
		}
		// An arch agent may also be a named agent with a night of its own
		// (the owner, 2026-12-11: sleep-train the arch agents with LoRA, as
		// of the other named agents). Two of them, Mikael and Raguel, are
		// profiles of Irie's own too — the arch session's; the named agent
		// does not take that profile (config.AgentProfile leaves it be), and
		// the night here is the agent's own mind, apart from the arch agent's
		// built-in sleep. So an arch agent's name is no bar to a night.
		if _, ok := Default().Profiles[name]; ok && !slices.Contains(arch.Names(), name) {
			bad("agents.%s: is one of %s's own profiles; give the agent another name", name, brand.Name)
		}
		if f := a.Home; strings.ContainsAny(f, "\n\r") || !filepath.IsAbs(f) && f != "~" && !strings.HasPrefix(f, "~/") {
			bad("agents.%s.home = %q: must be a /… or ~/… path", name, f)
		}
		if len(a.Night) > 0 && strings.TrimSpace(a.Night[0]) == "" {
			bad("agents.%s.night: its first word is the program to run", name)
		}
		if a.NightOrder < 0 {
			bad("agents.%s.night_order = %d: must be 1 or more, 1 sleeping first, or 0 for none", name, a.NightOrder)
		}
		for _, r := range a.Allow {
			if strings.TrimSpace(r) == "" || strings.ContainsAny(r, "\n\r") {
				bad("agents.%s.allow: each rule is one line, such as \"Bash(git log:*)\"", name)
				break
			}
		}
		if a.FrontTimeout < 0 || a.FrontTimeout > MaxFrontTimeout {
			bad("agents.%s.front_timeout = %s: must be between 0 and %s", name, a.FrontTimeout, MaxFrontTimeout)
		}
		if a.Front {
			fronts = append(fronts, name)
		}
	}
	if len(fronts) > 1 {
		bad("agents: front is set on %s; one agent at most takes the front door", strings.Join(fronts, " and "))
	}
	for _, title := range slices.Sorted(maps.Keys(c.Learn.Links)) {
		if u := c.Learn.Links[title]; strings.TrimSpace(title) == "" || !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
			bad("learn.links: %q = %q: a link needs a title and an http or https address", title, u)
		}
	}
	r := c.Route
	for _, p := range r.Profiles {
		switch _, isProfile := c.Profiles[p]; {
		case !isProfile:
			bad("route.profiles: %q is not a profile", p)
		case !hasPrior(r, p):
			bad("route.profiles: %q needs route.accuracy.%s and route.cost.%s", p, p, p)
		}
	}
	if r.MinAccuracy <= 0 || r.MinAccuracy > 1 {
		bad("route.min_accuracy = %v: must be above 0 and at most 1", r.MinAccuracy)
	}
	if r.LocalMinAccuracy <= 0 || r.LocalMinAccuracy > 1 {
		bad("route.local_min_accuracy = %v: must be above 0 and at most 1", r.LocalMinAccuracy)
	}
	if e := r.Embed; e.Model != "" {
		if u, err := url.Parse(e.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			bad("route.embed.url = %q: must be an http or https address, such as http://127.0.0.1:11434", e.URL)
		}
		if e.Near < 0 || e.Near >= 1 {
			bad("route.embed.near = %v: must be from 0 to below 1", e.Near)
		}
	}
	b := c.Bench
	if b.Runs < 1 || b.Runs > MaxBenchRuns {
		bad("bench.runs = %d: must be from 1 to %d", b.Runs, MaxBenchRuns)
	}
	if _, ok := c.Profiles[b.Judge]; !ok {
		bad("bench.judge = %q: must be a profile", b.Judge)
	}
	if b.Pass < 1 || b.Pass > 100 {
		bad("bench.pass = %d: must be from 1 to 100", b.Pass)
	}
	if b.Timeout < time.Minute {
		bad("bench.timeout = %v: must be at least a minute", b.Timeout)
	}
	if b.Rules < 1 || b.Rules > 200 {
		bad("bench.rules = %d: must be from 1 to 200", b.Rules)
	}
	if r.PriorWeight < 0 {
		bad("route.prior_weight = %d: must not be negative", r.PriorWeight)
	}
	if r.Pressure < 0 || r.Pressure > 100 {
		bad("route.pressure = %v: must be a percentage", r.Pressure)
	}
	if !slices.Contains(PermissionModes, r.DelegateMode) {
		bad("route.delegate_mode = %q: must be one of %s", r.DelegateMode, strings.Join(PermissionModes, ", "))
	}
	for _, p := range slices.Sorted(maps.Keys(r.Accuracy)) {
		for _, class := range slices.Sorted(maps.Keys(r.Accuracy[p])) {
			if !slices.Contains(route.Classes, class) {
				bad("route.accuracy.%s.%s: the classes are %s", p, class, strings.Join(route.Classes, ", "))
			} else if v := r.Accuracy[p][class]; v < 0 || v > 1 {
				bad("route.accuracy.%s.%s = %v: must be from 0 to 1", p, class, v)
			}
		}
	}
	for _, p := range slices.Sorted(maps.Keys(r.Cost)) {
		if r.Cost[p] < 0 {
			bad("route.cost.%s = %v: must not be negative", p, r.Cost[p])
		}
	}
	if c.Spawn.ReadyTimeout <= 0 {
		bad("spawn.ready_timeout = %v: must be positive", c.Spawn.ReadyTimeout)
	}
	if c.Spawn.CloseDelay < 0 {
		bad("spawn.close_delay = %v: must not be negative", c.Spawn.CloseDelay)
	}
	if c.Spawn.FollowUpWindow < 0 {
		bad("spawn.follow_up_window = %v: must not be negative", c.Spawn.FollowUpWindow)
	}
	if c.Spawn.FollowUpDelay < 0 {
		bad("spawn.follow_up_delay = %v: must not be negative", c.Spawn.FollowUpDelay)
	}
	for _, name := range slices.Sorted(maps.Keys(c.Profiles)) {
		p := c.Profiles[name]
		if !slices.Contains(Harnesses, p.Harness) {
			bad("profiles.%s.harness = %q: must be one of %s", name, p.Harness, strings.Join(Harnesses, ", "))
		}
		switch p.Task {
		case "", TaskArg:
		case TaskPaste:
			if p.Harness != "generic" {
				bad("profiles.%s.task = %q: only the generic harness takes its task by paste", name, p.Task)
			}
		default:
			bad("profiles.%s.task = %q: must be arg or paste", name, p.Task)
		}
		if strings.ContainsAny(p.Cost, "\n\r") {
			bad("profiles.%s.cost: must be one line", name)
		}
		if f := p.Folder; f != "" && (strings.ContainsAny(f, "\n\r") || !filepath.IsAbs(f) && f != "~" && !strings.HasPrefix(f, "~/")) {
			bad("profiles.%s.folder = %q: must be a /… or ~/… path", name, f)
		}
		if p.SDK && p.Harness != "claude-code" {
			bad("profiles.%s.sdk: only the claude-code harness runs on the Agent SDK", name)
		}
		// The switch types /model into the agent's terminal (DESIGN §6.4).
		if f := p.FallbackModel; f != "" {
			switch {
			case p.Harness != "claude-code" || p.Local != nil || p.SDK:
				bad("profiles.%s.fallback_model: only a Claude Code profile on Anthropic's models, in its terminal, switches models at a usage limit", name)
			case f != strings.TrimSpace(f) || strings.ContainsAny(f, " \t\r\n"):
				bad("profiles.%s.fallback_model = %q: must be one model name, such as claude-opus-5-5", name, f)
			case f == p.Model:
				bad("profiles.%s.fallback_model = %q: is the profile's own model", name, f)
			case slices.Contains(p.Args, "--disable-slash-commands"):
				bad("profiles.%s.fallback_model: the switch types /model, which --disable-slash-commands in args turns off", name)
			}
		}
		if p.Arch != "" {
			if a, ok := arch.Get(p.Arch); !ok || !a.Call {
				bad("profiles.%s.arch = %q: the arch agents a session can run as are %s", name, p.Arch, strings.Join(arch.Callable(), ", "))
			} else if p.Harness != "claude-code" {
				bad("profiles.%s.arch: only the claude-code harness runs as an arch agent yet", name)
			} else if passesAgent(p.Args) {
				bad("profiles.%s.args: a profile that runs as an arch agent passes no --agent or --agents of its own", name)
			}
		}
		if p.Agent != "" {
			if _, ok := c.Agents[p.Agent]; !ok {
				bad("profiles.%s.agent = %q: is not one of agents", name, p.Agent)
			} else if p.Harness != "claude-code" {
				bad("profiles.%s.agent: only the claude-code harness runs as a named agent yet", name)
			} else if p.Arch != "" {
				bad("profiles.%s: runs as an arch agent and a named agent at once", name)
			} else if passesAgent(p.Args) {
				bad("profiles.%s.args: a profile that runs as a named agent passes no --agent or --agents of its own", name)
			}
		}
		// Whether the skill is one of Irie's, and on, the spawn checks, and
		// says why when it isn't (internal/core/guide.go).
		switch s := p.Skill; {
		case s == "":
		case !skillName.MatchString(s) || len(s) > 64:
			bad("profiles.%s.skill = %q: not a skill's name: lowercase letters, digits and single hyphens, at most 64", name, s)
		case p.Harness != "claude-code":
			bad("profiles.%s.skill: only the claude-code harness starts on a skill of %s's yet", name, brand.Name)
		case !p.TakesSkills():
			bad("profiles.%s.skill: a profile that starts on a skill takes %s's skills; drop skills = false", name, brand.Name)
		}
		if l := p.Local; l != nil {
			switch {
			case !slices.Contains(Runtimes, l.Runtime):
				bad("profiles.%s.local.runtime = %q: must be one of %s", name, l.Runtime, strings.Join(Runtimes, ", "))
			case p.Harness != "claude-code":
				bad("profiles.%s.local: only the claude-code harness runs on a local model yet", name)
			case l.MinContext < 1:
				bad("profiles.%s.local.min_context = %d: must be positive", name, l.MinContext)
			case l.Peer != "" && l.Runtime != "llama-server":
				bad("profiles.%s.local.peer: only a llama-server profile runs on a peer's server", name)
			case l.Peer != "" && strings.ContainsAny(l.Peer, " /\t"):
				bad("profiles.%s.local.peer = %q: must be a peer's name, as "+brand.Slug+" peer list shows it", name, l.Peer)
			case l.Peer == "" && (c.Local.URL == "" || l.Runtime == "llama-server") && l.MinContext > c.Local.Context:
				bad("profiles.%s.local.min_context = %d is above local.context = %d, so "+brand.Name+"'s own server could never run it", name, l.MinContext, c.Local.Context)
			}
		}
		if p.Harness != "generic" {
			continue
		}
		if p.Command == "" {
			bad("profiles.%s.command: the generic harness needs a command", name)
		}
		for _, f := range [][2]string{{"model", p.Model}, {"effort", p.Effort}, {"permission_mode", p.PermissionMode}} {
			if f[1] != "" {
				bad("profiles.%s.%s = %q: the generic harness has no such setting; put the CLI's own flags in args", name, f[0], f[1])
			}
		}
	}
	if c.Local.Ollama != "" && !filepath.IsAbs(c.Local.Ollama) {
		bad("local.ollama = %q: must be an absolute path", c.Local.Ollama)
	}
	if c.Local.URL != "" {
		if u, err := url.Parse(c.Local.URL); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
			bad("local.url = %q: must be an http:// or https:// URL, such as http://127.0.0.1:11434", c.Local.URL)
		}
	}
	if c.Local.Port < 1 || c.Local.Port > 65535 {
		bad("local.port = %d: must be a TCP port", c.Local.Port)
	}
	if c.Local.LlamaPort < 1 || c.Local.LlamaPort > 65535 || c.Local.LlamaPort == c.Local.Port {
		bad("local.llama_port = %d: must be a TCP port other than local.port", c.Local.LlamaPort)
	}
	if c.Local.LlamaServer != "" && !filepath.IsAbs(c.Local.LlamaServer) {
		bad("local.llama_server = %q: must be an absolute path", c.Local.LlamaServer)
	}
	if c.Local.Models != "" && !pathLike(c.Local.Models) {
		bad("local.models = %q: must be a path", c.Local.Models)
	}
	for _, a := range c.Local.LlamaArgs {
		for _, own := range []string{"-m", "--model", "--host", "--port", "-c", "--ctx-size", "-np", "--parallel", "--alias", "-a"} {
			if a == own || strings.HasPrefix(a, own+"=") {
				bad("local.llama_args: %s is "+brand.Name+"'s to set; use local.models, local.llama_port, local.context or local.llama_slots", own)
			}
		}
	}
	if c.Local.Context < 2048 {
		bad("local.context = %d: must be at least 2048 tokens", c.Local.Context)
	}
	if c.Local.LlamaSlots < 1 || c.Local.LlamaSlots > MaxLlamaSlots {
		bad("local.llama_slots = %d: must be from 1 to %d", c.Local.LlamaSlots, MaxLlamaSlots)
	}
	if !slices.Contains(KVCaches, c.Local.KVCache) {
		bad("local.kv_cache = %q: must be one of %s", c.Local.KVCache, strings.Join(KVCaches, ", "))
	}
	if c.Local.MemoryGiB < 0 {
		bad("local.memory_gib = %d: must not be negative", c.Local.MemoryGiB)
	}
	if _, ok := c.Local.Env["OLLAMA_HOST"]; ok {
		bad("local.env: OLLAMA_HOST is " + brand.Name + "'s to set; use local.port, or local.url for a server you run")
	}
	for _, r := range c.Repos.Roots {
		if !pathLike(r) {
			bad("repos.roots: %q must be an absolute or ~/ path", r)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.Repos.Aliases)) {
		if !repoName.MatchString(name) {
			bad("repos.aliases: %q: a name is letters, digits, '.', '_' and '-', and starts with a letter or digit", name)
		}
		if p := c.Repos.Aliases[name]; !pathLike(p) {
			bad("repos.aliases.%s = %q: must be an absolute or ~/ path", name, p)
		}
	}
	if c.Worktree.Root != "" && !pathLike(c.Worktree.Root) {
		bad("worktree.root = %q: must be an absolute or ~/ path", c.Worktree.Root)
	}
	if b := c.Worktree.Base; b != "" && (strings.TrimSpace(b) == "" || strings.HasPrefix(b, "-")) {
		bad("worktree.base = %q: must name a commit, such as HEAD", c.Worktree.Base)
	}
	if !branchPrefix(c.Worktree.BranchPrefix) {
		bad("worktree.branch_prefix = %q: must be able to start a git branch name, such as "+brand.Slug+"/", c.Worktree.BranchPrefix)
	}
	for _, f := range c.Worktree.Copy {
		if !inRepo(f) {
			bad("worktree.copy: %q must be a path inside the repo", f)
		}
	}
	if !socketName.MatchString(c.Tmux.Socket) {
		bad("tmux.socket = %q: use letters, digits, '.', '_' and '-'", c.Tmux.Socket)
	}
	if c.Env.Capture != "login-shell" && c.Env.Capture != "none" {
		bad("env.capture = %q: must be login-shell or none", c.Env.Capture)
	}
	if c.Tmux.Path != "" && !filepath.IsAbs(c.Tmux.Path) {
		bad("tmux.path = %q: must be an absolute path", c.Tmux.Path)
	}
	if c.Journal.KeepDays < 1 {
		bad("journal.keep_days = %d: must be at least 1", c.Journal.KeepDays)
	}
	if c.Context.KeepDays < 0 {
		bad("context.keep_days = %d: must be 0, to keep contexts for good, or more", c.Context.KeepDays)
	}
	if c.Journal.ToolInput != "summary" && c.Journal.ToolInput != "none" {
		bad("journal.tool_input = %q: must be summary or none", c.Journal.ToolInput)
	}
	if c.Hold.Max <= 0 {
		bad("hold.max = %v: must be positive", c.Hold.Max)
	}
	if c.Usage.RebuildCard < 0 {
		bad("usage.rebuild_card = %v: must not be negative", c.Usage.RebuildCard)
	}
	if c.Usage.WakeMost < 0 {
		bad("usage.wake_most = %v: must be 0, for no limit, or more", c.Usage.WakeMost)
	}
	if !slices.Contains(LockChecks, c.Lock.Check) {
		bad("lock.check = %q: must be off or daily", c.Lock.Check)
	}
	if u, err := url.Parse(c.Lock.OSV); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		bad("lock.osv = %q: must be an address such as https://api.osv.dev", c.Lock.OSV)
	}
	for _, n := range c.Skills.Disabled {
		if !skillName.MatchString(n) || len(n) > 64 {
			bad("skills.disabled: %q is not a skill's name: lowercase letters, digits and single hyphens, at most 64", n)
		}
	}
	for _, n := range slices.Sorted(maps.Keys(c.Plugins.Manifests)) {
		// A manifest's name is its file's: plugins/<name>.toml.
		if !skillName.MatchString(n) || len(n) > 64 {
			bad("plugins.manifests: %q is not a manifest's name: lowercase letters, digits and single hyphens, at most 64, as its file plugins/%s.toml has", n, n)
		}
	}
	if c.Dog.Nudges < 0 {
		bad("dog.nudges = %d: must not be negative", c.Dog.Nudges)
	}
	for _, repo := range slices.Sorted(maps.Keys(c.Dog.Land)) {
		branch := c.Dog.Land[repo]
		switch {
		case strings.TrimSpace(repo) == "":
			bad("dog.land: a repo needs a name, such as " + brand.Slug)
		case !branchChars.MatchString(branch) || strings.HasPrefix(branch, "-") || strings.Contains(branch, ".."):
			bad("dog.land.%s = %q: must name a branch, such as live", repo, branch)
		}
	}
	n := c.Trod
	for _, f := range [][2]string{{"start", n.Start}, {"end", n.End}} {
		if _, _, ok := clockTime(f[1]); !ok {
			bad("trod.%s = %q: must be a time of day, such as 23:00", f[0], f[1])
		}
	}
	if n.Away < 0 {
		bad("trod.away = %v: must not be negative", n.Away)
	}
	if n.Nudges < 0 {
		bad("trod.nudges = %d: must not be negative", n.Nudges)
	}
	if n.Retry <= 0 {
		bad("trod.retry = %v: must be positive", n.Retry)
	}
	if n.Within < 0 {
		bad("trod.within = %v: must not be negative", n.Within)
	}
	if n.MaxWorking < 0 {
		bad("trod.max_working = %d: must not be negative", n.MaxWorking)
	}
	if n.MaxPlanUse <= 0 || n.MaxPlanUse > 100 {
		bad("trod.max_plan_use = %v: must be a percentage above 0", n.MaxPlanUse)
	}
	switch c.Lid.Awake {
	case LidWork, LidAlways, LidOff:
	default:
		bad("lid.awake = %q: must be %s, %s or %s", c.Lid.Awake, LidWork, LidAlways, LidOff)
	}
	if c.Lid.Grace < 0 {
		bad("lid.grace = %v: must not be negative", c.Lid.Grace)
	}
	if c.Lid.Battery < 0 || c.Lid.Battery > 100 {
		bad("lid.battery = %d: must be a percent from 0 to 100", c.Lid.Battery)
	}
	checkLines(bad, "trod.rules", n.Rules, maxTrodLines, "every message the trod bot sends")
	checkLines(bad, "trod.guidelines", n.Guidelines, maxTrodLines, "every message the trod bot sends")
	checkLines(bad, "spawn.preferences", c.Spawn.Preferences, maxPreferences, "what every session is told as it starts")
	checkLines(bad, "arch.mikael.good", c.Arch.Mikael.Good, maxGoodLines, "what every session "+brand.Mikael+" is with hears")
	for _, n := range []string{"mikael", "gabriel", "raphael", "raguel"} {
		if o := c.Arch.NightOrder(n); o < 0 {
			bad("arch.%s.night_order = %d: must be 1 or more, or 0 for none", n, o)
		}
	}
	g := c.Arch.Gabriel
	if g.Away < 0 || g.Word < 0 {
		bad("arch.gabriel.away and arch.gabriel.word must not be negative")
	}
	if g.Heavy <= 0 {
		bad("arch.gabriel.heavy = %v: must be above 0, a percent of one CPU", g.Heavy)
	}
	if g.Busy < 0 || g.Calm < 0 {
		bad("arch.gabriel.busy and arch.gabriel.calm must not be negative: give CPUs, or 0 for his own lines")
	} else if g.Busy > 0 && g.Calm > 0 && g.Calm <= g.Busy {
		bad("arch.gabriel.calm = %v: must be above arch.gabriel.busy = %v, so that nothing flaps", g.Calm, g.Busy)
	}
	if g.Boost < time.Minute || g.Boost > MaxBoost {
		bad("arch.gabriel.boost = %v: must be from 1m to %v", g.Boost, MaxBoost)
	}
	checkLines(bad, "arch.gabriel.spare", g.Spare, 100, "the apps "+brand.Gabriel+" never slows")
	ra := c.Arch.Raphael
	if ra.Core != 0 && ra.Core < MinRaphaelCore {
		bad("arch.raphael.core = %v: must be 0s, for never, or at least %v", ra.Core, MinRaphaelCore)
	}
	if ra.Every != 0 && ra.Every < 10*time.Minute {
		bad("arch.raphael.every = %v: must be 0s, for only when asked, or at least 10m", ra.Every)
	}
	checkLines(bad, "arch.raphael.known", ra.Known, 200, "the startup items "+brand.Raphael+" no longer flags")
	rg := c.Arch.Raguel
	if rg.Every < 0 {
		bad("arch.raguel.every = %v: must not be negative; 0s for only when asked", rg.Every)
	}
	if rg.Plans < 1 || rg.Plans > MaxRaguelPlans {
		bad("arch.raguel.plans = %d: must be from 1 to %d", rg.Plans, MaxRaguelPlans)
	}
	if f := rg.Folder; f != "" && !filepath.IsAbs(f) && f != "~" && !strings.HasPrefix(f, "~/") {
		bad("arch.raguel.folder = %q: must be an absolute path or start with ~/; \"\" for ~/Documents/%s Council", f, brand.Name)
	}
	switch c.Place.Mode {
	case PlaceLocal, PlaceAuto:
	default:
		bad("place.mode = %q: must be %q or %q", c.Place.Mode, PlaceLocal, PlaceAuto)
	}
	if c.Place.HeadroomCPUs < 0 || c.Place.HeadroomGiB < 0 {
		bad("place.headroom_cpus and headroom_gib must be 0 or more")
	}
	for _, name := range slices.Sorted(maps.Keys(c.Peers)) {
		if name == "" || len(name) > 30 || strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' }) {
			bad("peers.%s: a machine's name is up to 30 letters, digits, - or _", name)
		}
		for i, r := range c.Peers[name].Repos {
			if r == "" || strings.ContainsAny(r, "/ \t") {
				bad("peers.%s.repos[%d] = %q: must be a repo's @name", name, i, r)
			}
		}
	}
	rm := c.Remote
	if rm.Port < 1 || rm.Port > 65535 {
		bad("remote.port = %d: must be a port from 1 to 65535", rm.Port)
	}
	if rm.Link != "" {
		if u, err := url.Parse(rm.Link); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			bad("remote.link = %q: must be an http or https address, such as https://example.com/links/", rm.Link)
		}
	}
	if strings.ContainsFunc(rm.LinkLabel, unicode.IsControl) || utf8.RuneCountInString(rm.LinkLabel) > 20 {
		bad("remote.link_label = %q: must be one line of at most 20 characters", rm.LinkLabel)
	}
	if rm.Listen != "" && net.ParseIP(rm.Listen) == nil {
		bad("remote.listen = %q: must be an IP address of this machine, or empty for all of them", rm.Listen)
	}
	if strings.ContainsFunc(rm.Name, unicode.IsControl) || utf8.RuneCountInString(rm.Name) > 60 {
		bad("remote.name = %q: must be one line of at most 60 characters", rm.Name)
	}
	paneAt := map[int]string{}
	for _, id := range slices.Sorted(maps.Keys(rm.Panes)) {
		port := rm.Panes[id]
		switch {
		case !paneID.MatchString(id):
			bad("remote.panes: %q isn't a pane's id: its plugin's name, a dot and the pane's, as \"invoices.invoices\" = 7390", id)
		case port < 1024 || port > 65535:
			bad("remote.panes.%q = %d: must be a port from 1024 to 65535", id, port)
		case port == rm.Port:
			bad("remote.panes.%q = %d: the phone app has that port (remote.port)", id, port)
		case paneAt[port] != "":
			bad("remote.panes.%q = %d: %s has that port too", id, port, paneAt[port])
		}
		paneAt[port] = id
	}
	v := c.VPN
	if offered := VPNOffered(); !slices.Contains(offered, v.Provider) {
		if slices.Contains(VPNKinds, v.Provider) {
			bad("vpn.provider = %q: this copy of %s offers %s", v.Provider, brand.Name, strings.Join(offered, ", "))
		} else {
			bad("vpn.provider = %q: must be one of %s", v.Provider, strings.Join(offered, ", "))
		}
	}
	if m := v.Mullvad; m != "" && !pathLike(m) {
		bad("vpn.mullvad = %q: must be an absolute or ~ path, or empty for the usual places", m)
	}
	if m := v.CLI; m != "" && !pathLike(m) {
		bad("vpn.cli = %q: must be an absolute or ~ path, or empty for where the VPN's app puts it", m)
	}
	if strings.ContainsFunc(v.Server, unicode.IsControl) || len(v.Server) > 200 {
		bad("vpn.server = %q: must be one line of at most 200 characters", v.Server)
	}
	for key, argv := range map[string][]string{"vpn.status": v.Status, "vpn.connect": v.Connect, "vpn.disconnect": v.Disconnect} {
		if len(argv) > 0 && (argv[0] == "" || strings.HasPrefix(argv[0], "-")) {
			bad("%s = %q: must start with the program, by its path or its name", key, argv)
		}
	}
	for key, pattern := range map[string]string{"vpn.connected": v.Connected, "vpn.connecting": v.Connecting} {
		if _, err := regexp.Compile(pattern); err != nil {
			bad("%s = %q: must be a regular expression: %v", key, pattern, err)
		}
	}
	if f := c.Markets.Folder; f != "" && !pathLike(f) {
		bad("markets.folder = %q: must be an absolute or ~ path to the folder that holds your map, or empty for none", f)
	}
	br := c.Browser
	if !slices.Contains(BrowserConnectors, br.Connector) {
		bad("browser.connector = %q: must be on or off", br.Connector)
	}
	if br.Path != "" && !pathLike(br.Path) {
		bad("browser.path = %q: must be an absolute or ~ path to the browser's executable, or empty for Mullvad Browser", br.Path)
	} else if strings.HasSuffix(strings.TrimSuffix(br.Path, "/"), ".app") {
		bad("browser.path = %q: names an app; give the executable inside it, such as …/Contents/MacOS/mullvadbrowser", br.Path)
	}
	if br.Idle < 0 {
		bad("browser.idle = %s: must be 0 or more", br.Idle)
	}
	if br.Proxy != "" {
		if _, _, err := ParseProxy(br.Proxy); err != nil {
			bad("browser.proxy = %q: %v", br.Proxy, err)
		}
	}
	if u, err := url.Parse(br.Search); br.Search != "" && (err != nil || (u.Scheme != "https" && u.Scheme != "http") || !strings.Contains(br.Search, "%s")) {
		bad("browser.search = %q: must be an http or https address with %%s where the query goes", br.Search)
	}
	an := c.Anon
	for k, v := range map[string]string{"anon.route": an.Route, "anon.search_route": an.SearchRoute} {
		if !slices.Contains(AnonRoutes, v) {
			bad("%s = %q: must be mullvad or tor", k, v)
		}
	}
	for i, cc := range an.Countries {
		if len(cc) != 2 || strings.ToLower(cc) != cc || strings.Trim(cc, "abcdefghijklmnopqrstuvwxyz") != "" {
			bad("anon.countries[%d] = %q: must be a country's two-letter code in lower case, as Mullvad's relays have, such as \"se\"", i, cc)
		}
	}
	for k, v := range map[string]int{"anon.search_port": an.SearchPort, "anon.tor_port": an.TorPort} {
		if v < 1024 || v > 65000 {
			bad("%s = %d: must be a port from 1024 to 65000", k, v)
		}
	}
	if an.SearchPort >= an.TorPort && an.SearchPort < an.TorPort+100 {
		bad("anon.search_port = %d: the hundred ports from anon.tor_port = %d are the Tor compartments'", an.SearchPort, an.TorPort)
	}
	if an.Tor != "" && !pathLike(an.Tor) {
		bad("anon.tor = %q: must be an absolute or ~ path, or empty for the usual places", an.Tor)
	}
	checkMail(c.Mail, bad)
	checkExtension(c.Extension, bad)
	checkMaterialize(c.Materialize, bad)
	checkYoink(c.Yoink, bad)
	checkChat(c.Chat, bad)
	checkObsidian(c.Obsidian, bad)
	checkJammin(c.Jammin, bad)
	return errors.Join(errs...)
}

// Write prints c as TOML.
func (c Config) Write(w io.Writer) error {
	mullvad := PrivacyBuilt || slices.Contains(VPNOffered(), "mullvad")
	if VPNBuilt && PrivacyBuilt && WritingBuilt && MarketsBuilt && MailBuilt && BitwardenBuilt && TermsBuilt && ExtensionBuilt && YoinkBuilt && ChatBuilt && ObsidianBuilt && FoundingBuilt && JamminBuilt {
		return toml.NewEncoder(w).Encode(c)
	}
	// A build without a plugin (DESIGN §4.17) prints none of its keys:
	// they still load from a file, and do nothing.
	var b bytes.Buffer
	if err := toml.NewEncoder(&b).Encode(c); err != nil {
		return err
	}
	var m map[string]any
	if _, err := toml.Decode(b.String(), &m); err != nil {
		return err
	}
	plugins, _ := m["plugins"].(map[string]any)
	if !VPNBuilt {
		// Anonymous research still finds Mullvad by vpn.mullvad.
		if v, ok := m["vpn"].(map[string]any); ok && PrivacyBuilt {
			m["vpn"] = map[string]any{"mullvad": v["mullvad"]}
		} else {
			delete(m, "vpn")
		}
		delete(plugins, "vpn")
	} else if v, ok := m["vpn"].(map[string]any); ok && !mullvad {
		// A copy that offers no Mullvad, and has no anonymous research,
		// has no use for its CLI's path.
		delete(v, "mullvad")
	}
	if !PrivacyBuilt {
		delete(m, "anon")
		delete(m, "browser")
		delete(plugins, "privacy")
	}
	if !WritingBuilt {
		delete(m, "variorum")
		delete(plugins, "writing")
	}
	if !MarketsBuilt {
		delete(m, "markets")
		delete(plugins, "markets")
	}
	if !MailBuilt {
		delete(m, "mail")
		delete(plugins, "mail")
	}
	if !BitwardenBuilt {
		delete(plugins, "bitwarden")
	}
	if !TermsBuilt {
		delete(plugins, "terms")
	}
	if !ExtensionBuilt {
		delete(m, "extension")
		delete(plugins, "extension")
	}
	if !YoinkBuilt {
		delete(m, "yoink")
		delete(plugins, "yoink")
	}
	if !ChatBuilt {
		delete(m, "chat")
		delete(plugins, "chat")
	}
	if !ObsidianBuilt {
		delete(m, "obsidian")
		delete(plugins, "obsidian")
	}
	if !FoundingBuilt {
		delete(plugins, "founding")
	}
	if !JamminBuilt {
		delete(m, "jammin")
		delete(plugins, "jammin")
	}
	if len(plugins) == 0 {
		delete(m, "plugins")
	}
	return toml.NewEncoder(w).Encode(m)
}
