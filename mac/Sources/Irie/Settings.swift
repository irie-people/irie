import AppKit
import SwiftUI

// The Settings window (Irie > Settings…, ⌘,): every preference in one place.
// The app's own, its palette, light or dark, the terminal's text size and
// what the right side shows, live in its defaults. The rest are the core's
// config (DESIGN §5.5): the `config` op reads it, and writes each change
// into config.toml in place, comments and layout kept, and the core runs on
// it at once. A change the core refuses is put back, and the window says
// why.

// MARK: Wire

struct ConfigArgs: Encodable {
    var set: [ConfigSet] = []
}

/// A key and its new value; null puts the key back to its default.
struct ConfigSet: Encodable {
    var key: String
    var value: SettingValue
}

struct ConfigResult: Decodable {
    var path: String
    var config: CoreConfig
    /// Why config.toml would not load as it stands, when it would not.
    var problem: String?
}

/// The plugins op's arguments: with on, it first turns a plugin, or one
/// part of it, on or off (DESIGN §4.17), or with bundle, each plugin a
/// bundle names (docs/proposals/plugin-panes.md). The core knows which key
/// each takes in config.toml.
struct PluginsArgs: Encodable {
    var plugin: String?
    var part: String?
    var bundle: String?
    var on: Bool?
}

struct PluginsResult: Decodable {
    var plugins: [PluginInfo]
    /// Your bundles; nil from a core from before them.
    var bundles: [BundleInfo]?
}

/// One of Irie's plugins: features that go on and off together.
struct PluginInfo: Decodable, Equatable, Identifiable {
    var name: String
    var title: String
    var summary: String
    var on: Bool
    /// The words that set up each part in turn, such as :setup privacy.
    var setup: String?
    var parts: [Part]
    /// The manifest a plugin of your own comes from, in the plugins
    /// folder; nil for one of Irie's.
    var manifest: String?
    /// Why its manifest doesn't read: it has no switch until it does.
    var problem: String?

    var id: String { name }

    /// One feature of a plugin, and how far it is set up on the core's
    /// machine.
    struct Part: Decodable, Equatable, Identifiable {
        var name: String
        var title: String
        var summary: String
        /// The config key that turns it on; nil when it has none of its own.
        var `switch`: String?
        /// Its own switch, as config.toml has it.
        var on: Bool
        /// ready, off, needs, plugin_off or held.
        var state: String
        var detail: String
        /// The words that set it up, such as :setup anon.
        var setup: String?
        /// The tab it brings to the right sidebar (PluginPanes.swift), which
        /// shows while it is on.
        var pane: PluginPaneInfo?

        var id: String { name }

        /// It is on: ready, or needing something.
        var isOn: Bool { state == "ready" || state == "needs" }

        /// Its state in words, for a menu and a screen reader.
        var stateWords: String {
            switch state {
            case "ready": return "ready"
            // A pane that needs something has an app that doesn't answer.
            case "needs" where pane?.isWeb == true: return "not running"
            case "needs": return "needs setting up"
            case "held": return "not in \(Brand.name) yet"
            case "plugin_off": return "off with its plugin"
            default: return "off"
            }
        }
    }
}

/// A setting's value, as JSON.
enum SettingValue: Encodable, Equatable {
    case string(String), bool(Bool), int(Int), number(Double), strings([String]), table([String: String]), null

    func encode(to encoder: Encoder) throws {
        var c = encoder.singleValueContainer()
        switch self {
        case let .string(v): try c.encode(v)
        case let .bool(v): try c.encode(v)
        case let .int(v): try c.encode(v)
        case let .number(v): try c.encode(v)
        case let .strings(v): try c.encode(v)
        case let .table(v): try c.encode(v)
        case .null: try c.encodeNil()
        }
    }
}

/// A type a setting takes.
protocol SettingType: Equatable {
    var setting: SettingValue { get }
}

extension Bool: SettingType { var setting: SettingValue { .bool(self) } }
extension String: SettingType { var setting: SettingValue { .string(self) } }
extension Int: SettingType { var setting: SettingValue { .int(self) } }
extension Double: SettingType { var setting: SettingValue { .number(self) } }
extension Array: SettingType where Element == String { var setting: SettingValue { .strings(self) } }
extension Dictionary: SettingType where Key == String, Value == String { var setting: SettingValue { .table(self) } }

/// The core's config: the keys the window shows, by the file's names.
struct CoreConfig: Decodable, Equatable {
    var ui: UI
    var spawn: Spawn
    var profiles: [String: Profile]
    var local: Local
    var route: Route
    var repos: Repos
    var worktree: Worktree
    var usage: Usage
    var dog: Dog
    /// The trod bot; nil from a core from before it.
    var trod: Trod?
    /// VPN control (DESIGN §4.18); nil from a core from before it.
    var vpn: VPN?
    /// The context store (DESIGN §4.13); nil from a core from before it.
    var context: Context?

    struct VPN: Decodable, Equatable {
        var on: Bool
    }

    /// How long a closed session's conversation stays in the context store
    /// after its newest turn, in days; 0 keeps it for good.
    struct Context: Decodable, Equatable {
        var keepDays: Int
        enum CodingKeys: String, CodingKey { case keepDays = "keep_days" }
    }
    /// Nil from a core older than the learning settings.
    var learn: Learn?
    /// How macOS shows its own alerts (DESIGN §4.11); nil from a core
    /// older than the Alerts tab.
    var alerts: Alerts?

    /// The style of each of macOS's own alerts that System Settings
    /// doesn't let you change: "" as macOS has it, banners or alerts.
    struct Alerts: Decodable, Equatable {
        var background: String
        var privacy: String
    }

    struct UI: Decodable, Equatable {
        var redOnDone: Bool
        /// How a helper beside its session is drawn: browser or terminal.
        var helperStyle: String
        /// Where a new session goes in the list: last, first or next.
        var newTabs: String
        /// What the strip under the terminal shows: cheer or tips.
        var bar: String
        /// Where a link clicked in a terminal opens: rolodex or browser.
        var terminalLinks: String
        enum CodingKeys: String, CodingKey {
            case redOnDone = "red_on_done", helperStyle = "helper_style", newTabs = "new_tabs", bar
            case terminalLinks = "terminal_links"
        }

        init(from decoder: Decoder) throws {
            let c = try decoder.container(keyedBy: CodingKeys.self)
            redOnDone = try c.decode(Bool.self, forKey: .redOnDone)
            // A core from before helper styles has none: the cards.
            helperStyle = try c.decodeIfPresent(String.self, forKey: .helperStyle) ?? "browser"
            // A core from before new_tabs puts a new session last.
            newTabs = try c.decodeIfPresent(String.self, forKey: .newTabs) ?? "last"
            // A core from before ui.bar shows the phrases.
            bar = try c.decodeIfPresent(String.self, forKey: .bar) ?? "cheer"
            // A core from before terminal links leaves them to the Mac.
            terminalLinks = try c.decodeIfPresent(String.self, forKey: .terminalLinks) ?? "browser"
        }
    }

    struct Spawn: Decodable, Equatable {
        var defaultProfile: String
        var closeWhenDone: Bool
        var closeDelay: String
        /// Agent teams' teammates: panes beside their session, or off.
        var teammates: String
        /// How long after a jot one that reads as more for it goes to its
        /// agent; "0s" never. Nil from a core that does not.
        var followUpWindow: String?
        /// How you like agents to work, a line each, which every session is
        /// told as it starts. Nil from a core from before them.
        var preferences: [String]?
        enum CodingKeys: String, CodingKey {
            case defaultProfile = "default_profile", closeWhenDone = "close_when_done", closeDelay = "close_delay", teammates
            case followUpWindow = "follow_up_window", preferences
        }

        init(from decoder: Decoder) throws {
            let c = try decoder.container(keyedBy: CodingKeys.self)
            defaultProfile = try c.decode(String.self, forKey: .defaultProfile)
            closeWhenDone = try c.decode(Bool.self, forKey: .closeWhenDone)
            closeDelay = try c.decode(String.self, forKey: .closeDelay)
            // A core from before agent teams starts none.
            teammates = try c.decodeIfPresent(String.self, forKey: .teammates) ?? "off"
            followUpWindow = try c.decodeIfPresent(String.self, forKey: .followUpWindow)
            preferences = try c.decodeIfPresent([String].self, forKey: .preferences)
        }
    }

    struct Profile: Decodable, Equatable {
        var harness: String
        var command: String
        var model: String
        var effort: String
        var permissionMode: String
        var local: LocalModel?
        enum CodingKeys: String, CodingKey {
            case harness, command, model, effort, local
            case permissionMode = "permission_mode"
        }
    }

    struct LocalModel: Decodable, Equatable {
        var runtime: String
    }

    struct Local: Decodable, Equatable {
        var url: String
        var port: Int
        var context: Int
        var kvCache: String
        var memoryGib: Int
        enum CodingKeys: String, CodingKey {
            case url, port, context
            case kvCache = "kv_cache", memoryGib = "memory_gib"
        }
    }

    struct Route: Decodable, Equatable {
        var profiles: [String]
        var minAccuracy: Double
        /// A local model's floor; nil from a core that has none.
        var localMinAccuracy: Double?
        var failover: Bool
        var delegate: Bool
        var accuracy: [String: [String: Double]]
        var cost: [String: Double]
        enum CodingKeys: String, CodingKey {
            case profiles, failover, delegate, accuracy, cost
            case minAccuracy = "min_accuracy"
            case localMinAccuracy = "local_min_accuracy"
        }
    }

    struct Repos: Decodable, Equatable {
        var roots: [String]
        var aliases: [String: String]
    }

    struct Worktree: Decodable, Equatable {
        var base: String
        var branchPrefix: String
        var submodules: Bool
        enum CodingKeys: String, CodingKey {
            case base, submodules
            case branchPrefix = "branch_prefix"
        }
    }

    struct Usage: Decodable, Equatable {
        var statusLine: Bool
        enum CodingKeys: String, CodingKey { case statusLine = "status_line" }
    }

    struct Dog: Decodable, Equatable {
        var watch: Bool
        var nudges: Int
    }

    /// The trod bot (DESIGN §4.10). Durations are as the core writes them,
    /// such as "15m"; times of day as "23:00".
    struct Trod: Decodable, Equatable {
        var on: Bool
        var start: String
        var end: String
        var away: String
        var questions: Bool
        var nudges: Int
        var retry: String
        var within: String
        var maxWorking: Int
        var maxPlanUse: Double
        var keepAwake: Bool
        var rules: [String]
        var guidelines: [String]
        enum CodingKeys: String, CodingKey {
            case on, start, end, away, questions, nudges, retry, within, rules, guidelines
            case maxWorking = "max_working", maxPlanUse = "max_plan_use", keepAwake = "keep_awake"
        }
    }

    /// What helps you learn while your agents work (docs/proposals/learning.md).
    struct Learn: Decodable, Equatable {
        var tutor: String
        var visual: Bool
        /// Who draws the pictures: agent or tile; nil from a core older
        /// than the Teach tile.
        var pictures: String?
        var agentTips: Bool
        var links: [String: String]
        enum CodingKeys: String, CodingKey {
            case tutor, visual, pictures, links
            case agentTips = "agent_tips"
        }
    }

    /// The profiles by name, the default's first among equals: auto's own
    /// four in their order, then the rest.
    var profileNames: [String] {
        let builtIn = ["claude", "sonnet", "haiku", "local"].filter { profiles[$0] != nil }
        return builtIn + profiles.keys.filter { !builtIn.contains($0) }.sorted()
    }
}

/// A dotted config key, its parts quoted where TOML needs it, such as
/// profiles."my agent".model.
func configKey(_ parts: String...) -> String {
    parts.map { p in
        p.allSatisfy { $0.isASCII && ($0.isLetter || $0.isNumber || $0 == "_" || $0 == "-") } && !p.isEmpty
            ? p : "\"" + p.replacingOccurrences(of: "\\", with: "\\\\").replacingOccurrences(of: "\"", with: "\\\"") + "\""
    }.joined(separator: ".")
}

// MARK: Model

/// The core's config as the window shows it. A change shows at once; the
/// core then writes it to config.toml and runs on it, and its answer is
/// what the window shows from then on. Changes made faster than the core
/// answers go in order, a batch at a time, as `show` does.
@MainActor
final class SettingsModel: ObservableObject {
    @Published private(set) var config: CoreConfig?
    /// The config file, and why it would not load as it stands.
    @Published private(set) var path = ""
    @Published private(set) var problem: String?
    /// Why the core refused the last change it refused.
    @Published var error: String?
    /// Irie's plugins and how far each part is set up (DESIGN §4.17); nil
    /// from a core from before them.
    @Published private(set) var plugins: [PluginInfo]?
    /// Your bundles (docs/proposals/plugin-panes.md).
    @Published private(set) var bundles: [BundleInfo] = []
    /// Called once the core has taken a change: the agents' notes in the
    /// task bar's menu follow their profiles.
    var changed: @MainActor () -> Void = {}

    private let client: CoreClient
    private var pending: [ConfigSet] = []
    private var sending = false

    init(client: CoreClient) {
        self.client = client
    }

    /// Reads the config in effect, and the plugins.
    func load() async {
        do {
            take(try await client.call("config", ConfigArgs(), timeout: 5, as: ConfigResult.self))
        } catch {
            self.error = "Couldn’t read the settings: \(error.localizedDescription)"
        }
        await loadPlugins()
    }

    /// Reads how the plugins stand. A core from before them leaves them nil.
    func loadPlugins() async {
        if let r = try? await client.call("plugins", PluginsArgs(), timeout: 5, as: PluginsResult.self) {
            takePlugins(r)
        }
    }

    private func takePlugins(_ r: PluginsResult) {
        if r.plugins != plugins { plugins = r.plugins }
        if (r.bundles ?? []) != bundles { bundles = r.bundles ?? [] }
    }

    /// Turns a plugin, or one part of it, on or off, then reads the config
    /// again: its parts' switches show elsewhere too.
    func setPlugin(_ plugin: String, part: String? = nil, on: Bool) {
        setPlugins(PluginsArgs(plugin: plugin, part: part, on: on))
    }

    /// Turns each plugin a bundle names on or off at once.
    func setBundle(_ bundle: String, on: Bool) {
        setPlugins(PluginsArgs(bundle: bundle, on: on))
    }

    private func setPlugins(_ args: PluginsArgs) {
        Task {
            do {
                let r = try await client.call("plugins", args, timeout: 10, as: PluginsResult.self)
                takePlugins(r)
                error = nil
                changed()
            } catch {
                self.error = error.localizedDescription
                await loadPlugins()
            }
            if let r = try? await client.call("config", ConfigArgs(), timeout: 5, as: ConfigResult.self) { take(r) }
        }
    }

    /// A binding to one setting: it shows value and sends a change to key,
    /// showing it at once through apply.
    func binding<V: SettingType>(_ value: V, _ key: String, _ apply: @escaping (inout CoreConfig, V) -> Void) -> Binding<V> {
        Binding(get: { value }, set: { v in
            guard v != value, var c = self.config else { return }
            apply(&c, v)
            self.config = c
            self.send(ConfigSet(key: key, value: v.setting))
        })
    }

    func bind<V: SettingType>(_ c: CoreConfig, _ path: WritableKeyPath<CoreConfig, V>, _ key: String) -> Binding<V> {
        binding(c[keyPath: path], key) { $0[keyPath: path] = $1 }
    }

    func bind<V: SettingType>(profile name: String, _ p: CoreConfig.Profile,
                              _ path: WritableKeyPath<CoreConfig.Profile, V>, _ field: String) -> Binding<V> {
        binding(p[keyPath: path], configKey("profiles", name, field)) { $0.profiles[name]?[keyPath: path] = $1 }
    }

    /// Sends one setting by its key, for a setting the app knows only by
    /// its key, such as an arch agent's (op arch).
    func set(_ key: String, _ value: SettingValue) {
        send(ConfigSet(key: key, value: value))
    }

    /// Puts a key back to its default.
    func reset(_ key: String) {
        send(ConfigSet(key: key, value: .null))
    }

    private func send(_ set: ConfigSet) {
        pending.append(set)
        guard !sending else { return }
        sending = true
        Task {
            while !pending.isEmpty {
                let batch = pending
                pending = []
                do {
                    let r = try await client.call("config", ConfigArgs(set: batch), timeout: 10, as: ConfigResult.self)
                    // A change made since shows as it was made, until its own answer.
                    if pending.isEmpty { take(r) }
                    error = nil
                    changed()
                    await loadPlugins()
                } catch {
                    self.error = error.localizedDescription
                    if pending.isEmpty { await load() }
                }
            }
            sending = false
        }
    }

    private func take(_ r: ConfigResult) {
        config = r.config
        path = r.path
        problem = r.problem
    }

    /// Fills the model with a config no core sent, for `--snapshot`.
    func loadFixture(_ r: ConfigResult, plugins: [PluginInfo]? = nil, bundles: [BundleInfo] = []) {
        take(r)
        self.plugins = plugins
        self.bundles = bundles
    }
}

/// Light, dark, or as the system is: the app's own choice, kept in its
/// defaults and set on the whole app.
enum AppearanceChoice: String, CaseIterable, Identifiable {
    case system, light, dark

    static let defaultsKey = "appearance"

    var id: String { rawValue }

    var title: String {
        switch self {
        case .system: return "Match System"
        case .light: return "Light"
        case .dark: return "Dark"
        }
    }

    /// Sets the saved choice on the app.
    static func apply() {
        switch AppearanceChoice(rawValue: UserDefaults.standard.string(forKey: defaultsKey) ?? "") ?? .system {
        case .system: NSApp.appearance = nil
        case .light: NSApp.appearance = NSAppearance(named: .aqua)
        case .dark: NSApp.appearance = NSAppearance(named: .darkAqua)
        }
    }
}

// MARK: Window

@MainActor
struct SettingsView: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel

    enum Tab: String, CaseIterable, Identifiable {
        case general, tabs, appearance, agents, arch, trod, local, repos, plugins, learning, alerts

        var id: String { rawValue }

        var title: String {
            switch self {
            case .general: return "General"
            case .tabs: return "Tabs"
            case .appearance: return "Appearance"
            case .agents: return "Agents"
            case .arch: return "Arch Agents"
            case .trod: return "Trod Bot"
            case .local: return "Local Models"
            case .repos: return "Repos"
            case .plugins: return "Plugins"
            case .learning: return "Learning"
            case .alerts: return "Alerts"
            }
        }

        var icon: String {
            switch self {
            case .general: return "gearshape"
            case .tabs: return "rectangle.stack"
            case .appearance: return "paintpalette"
            case .agents: return "person.2"
            case .arch: return "shield.lefthalf.filled"
            case .trod: return "moon.stars"
            case .local: return "desktopcomputer"
            case .repos: return "folder"
            case .plugins: return "puzzlepiece.extension"
            case .learning: return "graduationcap"
            case .alerts: return "bell.badge"
            }
        }
    }

    static let size = CGSize(width: 760, height: 560)

    /// The app's defaults key for the tab on show, which the Plugins menu
    /// sets before it opens the window.
    static let tabKey = "settingsTab"
    @AppStorage(SettingsView.tabKey) private var tab = Tab.general.rawValue

    /// What the core's settings hang on: a core to ask, and one that knows
    /// the config op.
    private struct Reach: Equatable {
        var link: Store.Link
        var canConfigure: Bool
    }

    var body: some View {
        TabView(selection: $tab) {
            ForEach(Tab.allCases) { t in
                Self.page(t, model: model)
                    .tabItem { Label(t.title, systemImage: t.icon) }
                    .tag(t.rawValue)
            }
        }
        .frame(width: Self.size.width, height: Self.size.height)
        .tint(Theme.accent)
        .task(id: Reach(link: store.link, canConfigure: store.canConfigure)) {
            if case .online = store.link, store.canConfigure { await model.load() }
        }
    }

    /// One tab's page, which `--snapshot` also draws alone.
    @ViewBuilder
    static func page(_ t: Tab, model: SettingsModel) -> some View {
        switch t {
        case .general: GeneralSettings(model: model)
        case .tabs: TabsSettings(model: model)
        case .appearance: AppearanceSettings(model: model)
        case .agents: AgentSettings(model: model)
        case .arch: ArchSettings(model: model)
        case .trod: TrodSettings(model: model)
        case .local: LocalSettings(model: model)
        case .repos: RepoSettings(model: model)
        case .plugins: PluginSettings(model: model)
        case .learning: LearningSettings(model: model)
        case .alerts: AlertsSettings(model: model)
        }
    }
}

/// A tab: what the core refused, or why config.toml would not load, then
/// the tab's sections.
private struct SettingsForm<Content: View>: View {
    @ObservedObject var model: SettingsModel
    @ViewBuilder var content: Content

    var body: some View {
        Form {
            if let e = model.error {
                Section {
                    HStack(alignment: .firstTextBaseline) {
                        Label(e, systemImage: "exclamationmark.triangle.fill")
                            .foregroundStyle(Theme.needs)
                            .textSelection(.enabled)
                        Spacer()
                        Button("Dismiss") { model.error = nil }
                    }
                }
            }
            if let p = model.problem {
                Section {
                    Label("config.toml doesn’t load as it stands, so \(Brand.name) runs on what it loaded last. \(p)",
                          systemImage: "exclamationmark.triangle")
                        .foregroundStyle(Theme.needs)
                        .textSelection(.enabled)
                }
            }
            content
        }
        .formStyle(.grouped)
    }
}

/// The core's settings once it has said what they are, or why they can't
/// show.
@MainActor
private struct WithConfig<Content: View>: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel
    @ViewBuilder var content: (CoreConfig) -> Content

    var body: some View {
        switch store.link {
        case .online:
            if !store.canConfigure {
                ContentUnavailableView("This \(Brand.name) is too old for Settings", systemImage: "gearshape.arrow.triangle.2.circlepath",
                                       description: Text("Install a newer build to change these here, or edit config.toml."))
            } else if let c = model.config {
                content(c)
            } else if let e = model.error {
                ContentUnavailableView {
                    Label(e, systemImage: "exclamationmark.triangle")
                } actions: {
                    Button("Try Again") { Task { await model.load() } }
                }
            } else {
                ProgressView()
            }
        case .connecting:
            ProgressView()
        case let .offline(why):
            ContentUnavailableView("\(Brand.name) isn’t answering", systemImage: "bolt.horizontal.circle",
                                   description: Text("\(why) These settings are the core’s, so they show once it runs."))
        }
    }
}

// MARK: General

private struct GeneralSettings: View {
    @ObservedObject var model: SettingsModel

    /// How long a finished session waits before it closes.
    private static let delays = ["10s", "30s", "1m", "2m", "5m", "10m"]
    /// How long after a jot one that reads as more for it goes to its agent.
    private static let windows = ["0s", "1m", "2m", "5m", "10m"]
    /// How long the context store keeps a closed session's conversation, in
    /// days; 0 keeps it for good.
    private static let keeps = [7, 30, 90, 365, 0]

    private static func kept(_ days: Int) -> String {
        switch days {
        case 0: return "Forever"
        case 7: return "For a week"
        case 365: return "For a year"
        default: return "For \(days) days"
        }
    }

    var body: some View {
        WithConfig(model: model) { c in
            SettingsForm(model: model) {
                Section {
                    Toggle("Close sessions once they finish", isOn: model.bind(c, \.spawn.closeWhenDone, "spawn.close_when_done"))
                    Picker("After they have been quiet for", selection: model.bind(c, \.spawn.closeDelay, "spawn.close_delay")) {
                        ForEach(Self.delays + (Self.delays.contains(c.spawn.closeDelay) ? [] : [c.spawn.closeDelay]), id: \.self) { d in
                            Text(Self.spoken(d)).tag(d)
                        }
                    }
                    .disabled(!c.spawn.closeWhenDone)
                } header: {
                    Text("Sessions")
                } footer: {
                    footnote("Sessions that report back or ask you something stay open, and ⇧⌘T reopens the last one closed.")
                }
                Section {
                    let teams = model.bind(c, \.spawn.teammates, "spawn.teammates")
                    Toggle("Let Claude Code start agent teams", isOn: Binding(get: { teams.wrappedValue == "panes" },
                                                                             set: { teams.wrappedValue = $0 ? "panes" : "off" }))
                } header: {
                    Text("Agent teams")
                } footer: {
                    footnote("Each teammate runs in a terminal of its own, which the terminal view shows beside its session. Teammates are Claude Code sessions too, so a team uses more tokens. Sessions started from now on follow this.")
                }
                if let window = c.spawn.followUpWindow {
                    Section {
                        Picker("Add a jot to the one just sent", selection: model.binding(window, "spawn.follow_up_window") { $0.spawn.followUpWindow = $1 }) {
                            ForEach(Self.windows + (Self.windows.contains(window) ? [] : [window]), id: \.self) { w in
                                Text(w == "0s" ? "Never" : "Within " + Self.spoken(w)).tag(w)
                            }
                        }
                    } header: {
                        Text("Jots")
                    } footer: {
                        footnote("A jot that starts with “also”, “oh and”, “it”, “PS” or the like, or is only a link, a path or an error message, goes to the agent of the jot sent just before, in the same place, instead of starting one. Until it goes in, New task above the bar starts it apart.")
                    }
                }
                Section {
                    Toggle("Watch each jot until its work lands", isOn: model.bind(c, \.dog.watch, "dog.watch"))
                    LabeledContent("Send a jot back to finish") {
                        Stepper(value: model.bind(c, \.dog.nudges, "dog.nudges"), in: 0...5) {
                            Text(c.dog.nudges == 0 ? "Never" : c.dog.nudges == 1 ? "Once" : "Up to \(c.dog.nudges) times")
                        }
                    }
                    .disabled(!c.dog.watch)
                } header: {
                    Text("Jot dog")
                } footer: {
                    footnote("When a jot’s turn ends with work uncommitted or not yet in its branch, its card says what is left, and the dog sends it back between two of your prompts.")
                }
                if let keep = c.context?.keepDays {
                    Section {
                        Picker("Keep conversations", selection: model.binding(keep, "context.keep_days") { $0.context?.keepDays = $1 }) {
                            ForEach(Self.keeps + (Self.keeps.contains(keep) ? [] : [keep]), id: \.self) { d in
                                Text(Self.kept(d)).tag(d)
                            }
                        }
                    } header: {
                        Text("Conversations")
                    } footer: {
                        footnote("\(Brand.name) keeps each session’s conversation in git, a commit per turn, so you can fork it from any turn. Once a closed session’s last turn is this old, its conversation is deleted. Open sessions and turns you tagged stay.")
                    }
                }
                Section {
                    Toggle("Read cost and plan use from Claude Code’s status line", isOn: model.bind(c, \.usage.statusLine, "usage.status_line"))
                } header: {
                    Text("Usage")
                } footer: {
                    footnote("\(Brand.name) becomes the status line of the sessions it starts from now on, and runs yours inside it.")
                }
                ConfigFileSection(path: model.path)
            }
        }
    }

    /// 30s as "30 seconds", 2m as "2 minutes".
    static func spoken(_ d: String) -> String {
        guard let n = Int(d.dropLast()) else { return d }
        switch d.last {
        case "s": return n == 1 ? "1 second" : "\(n) seconds"
        case "m": return n == 1 ? "1 minute" : "\(n) minutes"
        case "h": return n == 1 ? "1 hour" : "\(n) hours"
        default: return d
        }
    }
}

/// Where the settings are kept, to open or find.
private struct ConfigFileSection: View {
    let path: String

    private var exists: Bool { FileManager.default.fileExists(atPath: path) }

    var body: some View {
        Section {
            LabeledContent("Config file") {
                Text((path as NSString).abbreviatingWithTildeInPath)
                    .font(.system(.callout, design: .monospaced))
                    .textSelection(.enabled)
            }
            HStack {
                Spacer()
                Button("Show in Finder") {
                    NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: exists ? path : (path as NSString).deletingLastPathComponent)])
                }
                Button("Open") { open() }
                    .disabled(!exists)
            }
        } footer: {
            footnote(exists
                 ? "Changes here are written to this file as you make them, with your comments and layout kept. A hand edit applies when \(Brand.name) next starts, or with your next change here."
                 : "There is no file yet: \(Brand.name) runs on its defaults, and your first change here makes it.")
        }
    }

    /// Opens the file in its app, or in TextEdit when no app takes .toml.
    private func open() {
        let url = URL(fileURLWithPath: path)
        if !NSWorkspace.shared.open(url) {
            NSWorkspace.shared.open([url], withApplicationAt: URL(fileURLWithPath: "/System/Applications/TextEdit.app"),
                                    configuration: NSWorkspace.OpenConfiguration())
        }
    }
}

// MARK: Appearance

@MainActor
private struct AppearanceSettings: View {
    @Environment(Store.self) private var store
    @Environment(\.openWindow) private var openWindow
    @ObservedObject var model: SettingsModel
    @AppStorage(Palette.defaultsKey) private var theme = Palette.standard.id
    @AppStorage(AppearanceChoice.defaultsKey) private var appearance = AppearanceChoice.system.rawValue
    @AppStorage(TerminalEngine.defaultsKey) private var engine = ""
    @AppStorage(TerminalSelection.copyKey) private var copyOnSelect = true
    @AppStorage(CodeThemes.defaultsKey) private var codeTheme = CodeThemes.standard
    @Environment(\.colorScheme) private var scheme

    var body: some View {
        SettingsForm(model: model) {
            Section {
                PalettePicker(selection: $theme)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 4)
                Picker("Appearance", selection: $appearance) {
                    ForEach(AppearanceChoice.allCases) { a in Text(a.title).tag(a.rawValue) }
                }
                .pickerStyle(.segmented)
                .onChange(of: appearance) { AppearanceChoice.apply() }
                HStack {
                    Spacer()
                    if let t = LookBook.shared.theme(theme) {
                        Button("Change “\(t.name)”…") { make(.edit(t.id)) }
                    }
                    Button("Make a Theme…") { make(.new) }
                }
            } header: {
                Text("Theme")
            } footer: {
                footnote("Each palette has a light and a dark set; \(Brand.name)’s status line in the terminal follows it too. Make a Theme starts from three colours of yours and works out the rest, easy to read in both.")
            }
            Section {
                LabeledContent("Yours") {
                    Text(LookBook.shared.layouts.isEmpty ? "None yet" : LookBook.shared.layouts.map(\.name).joined(separator: ", "))
                        .foregroundStyle(Theme.muted)
                        .lineLimit(1)
                }
                HStack {
                    Spacer()
                    Button("Edit Layouts…") { make(.layouts(saving: false)) }
                    Button("Save Layout…") { make(.layouts(saving: true)) }
                }
            } header: {
                Text("Layouts")
            } footer: {
                footnote("A layout keeps how the window is arranged: what the right side shows, the sidebar and which side it is on, the details panel, the right sidebar and the text size. View › Layout puts one back, and ⌃⌘1 to ⌃⌘9 your first nine; Fn+X Fn+L Fn+R reverses the window.")
            }
            // Zen's own layout, apart from the window's (Zen.swift).
            Section {
                ZenPicker(selection: Bindable(store.zen).layout)
                    .padding(.vertical, 4)
                // Centred's alone, but always there, so nothing below it
                // moves as the layout changes.
                Picker("Centred column", selection: Bindable(store.zen).columns) {
                    ForEach(ZenModel.widths, id: \.self) { n in Text("\(n) columns").tag(n) }
                }
                .pickerStyle(.segmented)
                .disabled(store.zen.layout != .centred)
                LabeledContent("Text size") {
                    HStack(spacing: 10) {
                        Stepper(value: Binding(get: { Int(store.zen.textSize ?? Double(store.windowFontSize)) },
                                               set: { store.setZenText(Double($0)) }), in: 9...28) {
                            Text(store.zen.textSize.map { "\(Int($0)) pt" } ?? "\(Int(store.windowFontSize)) pt, as the window")
                                .monospacedDigit()
                        }
                        // Always there, so the stepper never moves.
                        Button("Same as the Window") { store.setZenText(nil) }
                            .disabled(store.zen.textSize == nil)
                    }
                }
                Toggle("Fill the screen", isOn: Binding(get: { store.zen.fullScreen }, set: { store.setZenFullScreen($0) }))
                // The calm settings, which the core keeps (Zen.swift).
                Toggle("Ask the agent to be gentle", isOn: Binding(get: { store.zen.gentle }, set: { store.setZenCalm(gentle: $0) }))
                    .help("Zen asks each agent it shows to keep its words short, plain and kind, one question at a time")
                Picker("Rests", selection: Binding(get: { store.zen.breaks }, set: { store.setZenCalm(breaks: $0) })) {
                    Text("Off").tag(0)
                    Text("Every 25 minutes").tag(25)
                    Text("Every 50 minutes").tag(50)
                    Text("Every 90 minutes").tag(90)
                    if ![0, 25, 50, 90].contains(store.zen.breaks) {
                        Text("Every \(store.zen.breaks) minutes").tag(store.zen.breaks)
                    }
                }
                .help("After this long at the computer, zen offers a rest with a breath to follow; five minutes away counts as one")
                Toggle("A word late at night", isOn: Binding(get: { store.zen.night }, set: { store.setZenCalm(night: $0) }))
                    .help("Between 23:00 and 05:00, zen says once that your agents can carry on without you")
                LabeledContent("History") {
                    Button("Your Zen…") { store.zen.historyShown = true }
                        .help("Each zen you’ve had, and the way back to any of them")
                }
            } header: {
                Text("Zen")
            } footer: {
                footnote("Zen is a calm place, where you come before the work. Fn+Z, or View › Enter Zen Mode, shows the session on show with only its own panes, its card a bubble over the terminal, full screen unless you turn that off; Fn+Z again gives the window back as it was. Another session that would like you shows as one soft line. Zen teaches one small thing at a time, only when the moment is calm, and each change you keep becomes a version of your zen, kept on this Mac: Your Zen… shows them all, and the way back to any. ⌘+ and ⌘- in zen change zen’s own text size. Zen is no treatment: if things feel heavy, findahelpline.com lists free, confidential helplines near you.")
            }
            Section {
                Picker("On the right", selection: Bindable(store).showTerminal) {
                    Text("Conversation").tag(false)
                    Text("Terminal").tag(true)
                }
                .pickerStyle(.segmented)
                LabeledContent("Terminal text") {
                    Stepper(value: Binding(get: { Int(store.windowFontSize) }, set: { store.setWindowFontSize(CGFloat($0)) }), in: 9...28) {
                        Text("\(Int(store.windowFontSize)) pt").monospacedDigit()
                    }
                }
                if TerminalEngine.built.count > 1 {
                    Picker("Terminal drawn by", selection: Binding(get: { TerminalEngine.named(engine).rawValue }, set: { engine = $0 })) {
                        ForEach(TerminalEngine.built) { e in Text(e.title).tag(e.rawValue) }
                    }
                    .pickerStyle(.segmented)
                }
                Toggle("Copy text as you select it", isOn: $copyOnSelect)
            } header: {
                Text("Window")
            } footer: {
                footnote((TerminalEngine.built.count > 1
                    ? "View › Show Terminal (⌥⌘T) and ⌘+ and ⌘- change these too. Ghostty draws the terminals with your own Ghostty config, and its split keys move between a session and its teammates."
                    : "View › Show Terminal (⌥⌘T) and ⌘+ and ⌘- change these too.")
                    + " In the terminal, drag to select, double-click for a word and triple-click for a line; a click still goes to the agent.")
            }
            Section {
                switch (store.link, model.config) {
                case let (.online, c?):
                    Picker("Open links in", selection: model.bind(c, \.ui.terminalLinks, "ui.terminal_links")) {
                        Text("Panes").tag("rolodex")
                        Text("Your Browser").tag("browser")
                    }
                    .pickerStyle(.segmented)
                default:
                    Picker("Open links in", selection: .constant(store.terminalLinks)) {
                        Text("Panes").tag("rolodex")
                        Text("Your Browser").tag("browser")
                    }
                    .pickerStyle(.segmented)
                    .disabled(true)
                }
            } header: {
                Text("Links in the Terminal")
            } footer: {
                footnote("⌘-click a link in a terminal to open it. In the panes, a page opens on a Browser card beside its session, or on the one that shows it already, and a file on the Code card at its line. ⇧⌘-click opens a link in the other place. A mail address, a folder or a picture opens in its own app either way; an app or a script is shown in Finder, never run.")
            }
            Section {
                Picker("Code colours", selection: $codeTheme) {
                    ForEach(CodeThemes.families) { f in Text(f.name).tag(f.id) }
                }
                CodeSample(theme: CodeThemes.theme(codeTheme, dark: scheme == .dark))
                    .frame(maxWidth: .infinity, alignment: .leading)
            } header: {
                Text("Code")
            } footer: {
                footnote("How code cards in the panes colour code. A theme with a light and a dark set follows the window’s appearance; \(Brand.name)’s own takes the terminal’s colours. A card’s ⋯ menu changes it too.")
            }
            Section {
                switch (store.link, model.config) {
                case let (.online, c?):
                    Picker("Helpers look like", selection: model.bind(c, \.ui.helperStyle, "ui.helper_style")) {
                        Text("Browser").tag("browser")
                        Text("Terminal").tag("terminal")
                    }
                    .pickerStyle(.segmented)
                default:
                    Picker("Helpers look like", selection: .constant(store.helperStyle)) {
                        Text("Browser").tag("browser")
                        Text("Terminal").tag("terminal")
                    }
                    .pickerStyle(.segmented)
                    .disabled(true)
                }
            } header: {
                Text("Helpers")
            } footer: {
                footnote("A helper is a subagent its session started. Click one, or press ⇧⌘H, to see its work beside the conversation: as cards and plain words, or as a terminal. ⌘[ and ⌘] step through them.")
            }
            Section {
                switch (store.link, model.config) {
                case let (.online, c?):
                    Toggle("Draw finished sessions in red", isOn: model.bind(c, \.ui.redOnDone, "ui.red_on_done"))
                default:
                    Toggle("Draw finished sessions in red", isOn: .constant(store.redOnDone))
                        .disabled(true)
                }
            } footer: {
                footnote("Red is otherwise kept for what needs you; done is green.")
            }
        }
    }
}

extension AppearanceSettings {
    /// Opens Make a Theme on what was asked for (ThemeMaker.swift).
    fileprivate func make(_ r: LookBook.Request) {
        LookBook.shared.request = r
        openWindow(id: ThemeMaker.windowID)
    }
}

/// The palettes as small pictures of the sidebar, in the mode the window
/// is drawn in: Irie's, then yours.
private struct PalettePicker: View {
    @Binding var selection: String
    @Environment(\.colorScheme) private var scheme

    var body: some View {
        LazyVGrid(columns: [GridItem(.adaptive(minimum: 104, maximum: 120), spacing: 14)], spacing: 12) {
            ForEach(Palette.all + LookBook.shared.themes.map(\.palette)) { p in
                let on = selection == p.id
                Button { selection = p.id } label: {
                    VStack(spacing: 6) {
                        swatch(scheme == .dark ? p.dark : p.light, on: on)
                        Text(p.name)
                            .font(Theme.font(12, on ? .bold : .regular))
                            .foregroundStyle(on ? Theme.ink : Theme.muted)
                    }
                }
                .buttonStyle(.plain)
                .accessibilityLabel(p.name)
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
    }

    /// The sidebar's ground with the sun and waves, a selected card edged
    /// in the accent, and a quiet card.
    private func swatch(_ s: Swatches, on: Bool) -> some View {
        RoundedRectangle(cornerRadius: 10, style: .continuous)
            .fill(Color(hex: s.sidebar))
            .frame(width: 104, height: 68)
            .overlay(alignment: .topLeading) {
                VStack(alignment: .leading, spacing: 5) {
                    HStack(spacing: 4) {
                        Circle().fill(Color(hex: s.sun)).frame(width: 9, height: 9)
                        Capsule().fill(Color(hex: s.waves)).frame(width: 20, height: 4)
                    }
                    RoundedRectangle(cornerRadius: 4, style: .continuous)
                        .fill(Color(hex: s.selection))
                        .overlay(RoundedRectangle(cornerRadius: 4, style: .continuous).strokeBorder(Color(hex: s.accent), lineWidth: 1.5))
                        .frame(height: 13)
                    RoundedRectangle(cornerRadius: 4, style: .continuous)
                        .fill(Color(hex: s.card))
                        .overlay(RoundedRectangle(cornerRadius: 4, style: .continuous).strokeBorder(Color(hex: s.edge), lineWidth: 1))
                        .frame(height: 13)
                }
                .padding(9)
            }
            .overlay(RoundedRectangle(cornerRadius: 10, style: .continuous)
                .strokeBorder(on ? Theme.accent : Theme.edge, lineWidth: on ? 2.5 : 1))
    }
}

// MARK: Agents

@MainActor
private struct AgentSettings: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel
    /// The profile open to edit.
    @State private var editing = "claude"

    var body: some View {
        WithConfig(model: model) { c in
            SettingsForm(model: model) {
                Section {
                    Picker("New tasks run on", selection: model.bind(c, \.spawn.defaultProfile, "spawn.default_profile")) {
                        Text("auto · the cheapest agent that does each task well").tag("auto")
                        ForEach(c.profileNames, id: \.self) { name in Text(label(name, c)).tag(name) }
                    }
                } footer: {
                    footnote("A +agent word in a task’s text runs that task on another, such as +sonnet.")
                }
                if let prefs = c.spawn.preferences {
                    Section {
                        LineList(lines: prefs, prompt: "Add a preference, such as “Ask before you push.”") {
                            model.binding(prefs, "spawn.preferences") { $0.spawn.preferences = $1 }.wrappedValue = $0
                        }
                    } header: {
                        ListHeader(title: "Your preferences", reset: { model.reset("spawn.preferences") })
                    } footer: {
                        footnote("Every Claude Code session is told these as it starts, so agents work the way you like, such as how short a text to you should be.")
                    }
                }
                Section {
                    Picker("Agent", selection: $editing) {
                        ForEach(c.profileNames, id: \.self) { name in Text(name).tag(name) }
                    }
                    if let p = c.profiles[editing] {
                        ProfileEditor(model: model, name: editing, profile: p)
                    }
                } header: {
                    Text("Each agent")
                }
                RouteSection(model: model, config: c)
            }
            .onAppear { if c.profiles[editing] == nil, let first = c.profileNames.first { editing = first } }
        }
    }

    /// A profile with what it runs, as the + list says.
    private func label(_ name: String, _ c: CoreConfig) -> String {
        if let note = store.agents.first(where: { $0.name == name })?.note, !note.isEmpty {
            return "\(name) · \(note)"
        }
        guard let p = c.profiles[name] else { return name }
        return ([name] + [p.model, p.effort].filter { !$0.isEmpty }).joined(separator: " · ")
    }
}

/// One profile's model, effort and permissions. A Claude Code profile takes
/// them; a local one names its model on the local server and takes
/// permissions, since its Claude Code asks as any does (the core passes the
/// mode to both, internal/harness/claude); a generic one is set in the file.
private struct ProfileEditor: View {
    @ObservedObject var model: SettingsModel
    let name: String
    let profile: CoreConfig.Profile

    /// Claude Code's models by their full names.
    private static let models = [("Fable 5.2", "claude-fable-5-2"), ("Fable 5.1", "claude-fable-5-1"),
                                 ("Opus 5.5", "claude-opus-5-5"), ("Sonnet 5.5", "claude-sonnet-5-5"),
                                 ("Haiku 5.5", "claude-haiku-5-5")]
    /// `claude --effort`'s levels.
    private static let efforts = ["low", "medium", "high", "xhigh", "max"]
    /// `claude --permission-mode`'s modes.
    private static let modes = [("Auto", "auto"), ("Accept edits", "acceptEdits"), ("Plan only", "plan"),
                                ("Don’t ask", "dontAsk"), ("Bypass permissions", "bypassPermissions")]

    var body: some View {
        if profile.harness != "claude-code" {
            LabeledContent("Runs", value: profile.command)
            Text("An agent on the generic harness is set up in config.toml, with its own flags in args.")
                .font(.callout)
                .foregroundStyle(.secondary)
        } else if profile.local != nil {
            LabeledContent("Runs") { Text("Claude Code on a local model").foregroundStyle(.secondary) }
            CommitField(title: "Model", prompt: "the one \(Brand.slug) setup local chose",
                        value: model.bind(profile: name, profile, \.model, "model"))
            permissions
        } else {
            Picker("Model", selection: model.bind(profile: name, profile, \.model, "model")) {
                Text("Claude Code’s default").tag("")
                ForEach(Self.models, id: \.1) { m in Text(m.0).tag(m.1) }
                if !profile.model.isEmpty, !Self.models.contains(where: { $0.1 == profile.model }) {
                    Text(profile.model).tag(profile.model)
                }
            }
            Picker("Effort", selection: model.bind(profile: name, profile, \.effort, "effort")) {
                Text("Claude Code’s default").tag("")
                ForEach(Self.efforts + (Self.efforts.contains(profile.effort) || profile.effort.isEmpty ? [] : [profile.effort]), id: \.self) { e in
                    Text(e == "xhigh" ? "Extra high" : e.prefix(1).uppercased() + e.dropFirst()).tag(e)
                }
            }
            permissions
        }
    }

    /// `claude --permission-mode`, for a Claude Code profile on Claude or on
    /// a local model.
    private var permissions: some View {
        Picker("Permissions", selection: model.bind(profile: name, profile, \.permissionMode, "permission_mode")) {
            Text("Claude Code’s default").tag("")
            ForEach(Self.modes, id: \.1) { m in Text(m.0).tag(m.1) }
            if !profile.permissionMode.isEmpty, !Self.modes.contains(where: { $0.1 == profile.permissionMode }) {
                Text(profile.permissionMode).tag(profile.permissionMode)
            }
        }
    }
}

/// How auto picks an agent (DESIGN §6.4).
private struct RouteSection: View {
    @ObservedObject var model: SettingsModel
    let config: CoreConfig
    /// The floor while its slider is dragged; sent when it is let go.
    @State private var floor: Double?
    /// The same for local models.
    @State private var localFloor: Double?

    var body: some View {
        let c = config
        Section {
            Toggle("Carry on with a cheaper agent at a usage limit", isOn: model.bind(c, \.route.failover, "route.failover"))
            Toggle("Let agents hand subtasks to cheaper ones", isOn: model.bind(c, \.route.delegate, "route.delegate"))
            LabeledContent("Accuracy floor") {
                HStack {
                    Slider(value: Binding(get: { floor ?? c.route.minAccuracy }, set: { floor = $0 }), in: 0.5...1) { editing in
                        guard !editing, let f = floor else { return }
                        model.bind(c, \.route.minAccuracy, "route.min_accuracy").wrappedValue = (f * 100).rounded() / 100
                        floor = nil
                    }
                    .frame(width: 200)
                    Text("\(Int(((floor ?? c.route.minAccuracy) * 100).rounded()))%")
                        .monospacedDigit()
                        .frame(width: 40, alignment: .trailing)
                }
            }
            if let local = c.route.localMinAccuracy {
                LabeledContent("Floor for local models") {
                    HStack {
                        Slider(value: Binding(get: { localFloor ?? local }, set: { localFloor = $0 }), in: 0.3...1) { editing in
                            guard !editing, let f = localFloor else { return }
                            model.binding(local, "route.local_min_accuracy") { $0.route.localMinAccuracy = $1 }.wrappedValue = (f * 100).rounded() / 100
                            localFloor = nil
                        }
                        .frame(width: 200)
                        Text("\(Int(((localFloor ?? local) * 100).rounded()))%")
                            .monospacedDigit()
                            .frame(width: 40, alignment: .trailing)
                    }
                }
            }
        } header: {
            Text("Auto")
        } footer: {
            footnote("Auto runs each task on the agent with the lowest cost per success among those at least this accurate for the task’s size. At 90% medium work stays on the strongest. A local model costs no tokens, so it can have a lower floor and take more of the work.")
        }
        Section {
            ForEach(routable, id: \.self) { name in
                Toggle(isOn: picks(name)) {
                    HStack(spacing: 6) {
                        Text(name)
                        Text(runs(name)).foregroundStyle(.secondary)
                    }
                }
                .disabled(c.route.profiles == [name])
            }
        } header: {
            Text("Auto picks from")
        }
    }

    /// What a profile runs: its model, or a local one.
    private func runs(_ name: String) -> String {
        guard let p = config.profiles[name] else { return "" }
        return p.local != nil ? "a local model" : p.model.isEmpty ? "Claude Code’s default model" : p.model
    }

    /// The profiles auto can weigh: those with a starting accuracy and cost.
    private var routable: [String] {
        config.profileNames.filter { config.route.accuracy[$0] != nil && config.route.cost[$0] != nil }
    }

    private func picks(_ name: String) -> Binding<Bool> {
        let list = model.bind(config, \.route.profiles, "route.profiles")
        return Binding(get: { config.route.profiles.contains(name) }, set: { on in
            list.wrappedValue = on ? config.route.profiles + [name] : config.route.profiles.filter { $0 != name }
        })
    }
}

// MARK: Local models

private struct LocalSettings: View {
    @ObservedObject var model: SettingsModel
    /// Whether the window shows a server you run, before its address is in.
    @State private var external: Bool?

    /// Context lengths in tokens; 64k is Ollama's advice for coding agents.
    private static let contexts = [16384, 32768, 65536, 131072, 262144]
    private static let caches = [("f16, full size", "f16"), ("q8_0, about half the memory", "q8_0"), ("q4_0, about a quarter", "q4_0")]

    var body: some View {
        WithConfig(model: model) { c in
            let ext = external ?? !c.local.url.isEmpty
            SettingsForm(model: model) {
                Section {
                    Picker("Ollama server", selection: Binding(get: { ext }, set: { on in
                        external = on
                        if !on, !c.local.url.isEmpty { model.reset("local.url") }
                    })) {
                        Text("\(Brand.name) runs its own").tag(false)
                        Text("One you run").tag(true)
                    }
                    .pickerStyle(.radioGroup)
                    if ext {
                        CommitField(title: "Address", prompt: "http://127.0.0.1:11434", value: model.bind(c, \.local.url, "local.url"))
                    } else {
                        CommitField(title: "Port", prompt: "11435", value: Binding(
                            get: { String(c.local.port) },
                            set: { if let n = Int($0) { model.bind(c, \.local.port, "local.port").wrappedValue = n } }))
                    }
                } header: {
                    Text("Server")
                } footer: {
                    footnote("+local and +ollama:<model> run Claude Code on a model of this server. \(Brand.name)’s own listens on 127.0.0.1 only.")
                }
                Section {
                    Picker("Context", selection: model.bind(c, \.local.context, "local.context")) {
                        ForEach(Self.contexts + (Self.contexts.contains(c.local.context) ? [] : [c.local.context]), id: \.self) { n in
                            Text(n % 1024 == 0 ? "\(n / 1024)k tokens" : "\(n) tokens").tag(n)
                        }
                    }
                    Picker("Context cache", selection: model.bind(c, \.local.kvCache, "local.kv_cache")) {
                        ForEach(Self.caches, id: \.1) { m in Text(m.0).tag(m.1) }
                    }
                    LabeledContent("Memory for models") {
                        Stepper(value: model.bind(c, \.local.memoryGib, "local.memory_gib"), in: 0...1024, step: 2) {
                            Text(c.local.memoryGib == 0 ? "Two thirds of this Mac’s" : "\(c.local.memoryGib) GB")
                        }
                    }
                } header: {
                    Text("\(Brand.name)’s own server")
                } footer: {
                    footnote("These apply when \(Brand.name)’s own server next starts. Below 64k tokens a coding agent loses its instructions.")
                }
                .disabled(ext)
            }
        }
    }
}

// MARK: Repos

/// What helps you learn while your agents work (docs/proposals/learning.md):
/// tutor mode and its pictures, Irie's tips, and your own links.
private struct LearningSettings: View {
    @ObservedObject var model: SettingsModel
    @State private var title = ""
    @State private var url = ""

    var body: some View {
        WithConfig(model: model) { c in
            SettingsForm(model: model) {
                if let l = c.learn {
                    Section {
                        Picker("Tutor mode", selection: model.bind(c, \.learn!.tutor, "learn.tutor")) {
                            Text("Off").tag("off")
                            Text("Explain as it goes").tag("explain")
                            Text("Teach me").tag("teach")
                        }
                        .pickerStyle(.radioGroup)
                        Toggle("Draw a picture where it helps", isOn: model.bind(c, \.learn!.visual, "learn.visual"))
                            .disabled(l.tutor == "off")
                        if let pictures = l.pictures {
                            Picker("Drawn by", selection: model.binding(pictures, "learn.pictures") { $0.learn?.pictures = $1 }) {
                                Text("A local model, in the Teach tile: no tokens").tag("tile")
                                Text("The agent, in its replies: uses tokens").tag("agent")
                            }
                            .pickerStyle(.radioGroup)
                            .disabled(l.tutor == "off" || !l.visual)
                        }
                    } header: {
                        Text("Tutor mode")
                    } footer: {
                        footnote(Self.about(l.tutor) + " Sessions started from now on follow this; +explain or +teach in a task sets it for that task alone."
                            + (l.pictures == nil ? "" : " In the Teach tile (Help › Teach Tile, ⌃⌘T), a local model draws what you ask to have explained, from the session’s conversation, and the agent is asked to draw none, which saves the tokens its diagrams cost."))
                    }
                    Section {
                        Toggle("Show \(Brand.name)’s tips under Claude Code’s spinner", isOn: model.bind(c, \.learn!.agentTips, "learn.agent_tips"))
                    } header: {
                        Text("Tips")
                    } footer: {
                        footnote("Now and then, among Claude Code’s own tips, marked “\(Brand.name) tip”. Claude Code’s own setting to hide tips hides these too.")
                    }
                    Section {
                        ForEach(l.links.keys.sorted(), id: \.self) { name in
                            HStack {
                                Image(systemName: "link").foregroundStyle(Theme.muted)
                                Text(name).fontWeight(.semibold)
                                Text(l.links[name] ?? "").foregroundStyle(.secondary).lineLimit(1).truncationMode(.middle)
                                Spacer()
                                Button {
                                    var m = l.links
                                    m[name] = nil
                                    model.bind(c, \.learn!.links, "learn.links").wrappedValue = m
                                } label: { Image(systemName: "minus.circle") }
                                    .buttonStyle(.borderless)
                                    .help("Remove")
                                    .accessibilityLabel("Remove \(name)")
                            }
                        }
                        HStack {
                            TextField("Title", text: $title).frame(maxWidth: 160)
                            TextField("https://", text: $url)
                            Button("Add") {
                                var m = l.links
                                m[title.trimmingCharacters(in: .whitespaces)] = url.trimmingCharacters(in: .whitespaces)
                                model.bind(c, \.learn!.links, "learn.links").wrappedValue = m
                                title = ""
                                url = ""
                            }
                            .disabled(!addable)
                        }
                    } header: {
                        Text("Your links")
                    } footer: {
                        footnote("They come first in Help > Learning Resources, before the free courses \(Brand.name) links to.")
                    }
                } else {
                    Section {
                        Text("This \(Brand.name)’s core is older than the learning settings. Install the new build to set them here.")
                            .foregroundStyle(.secondary)
                    }
                }
            }
        }
    }

    private var addable: Bool {
        let u = url.trimmingCharacters(in: .whitespaces)
        return !title.trimmingCharacters(in: .whitespaces).isEmpty && (u.hasPrefix("https://") || u.hasPrefix("http://")) && u.count > 8
    }

    /// What a tutor mode does, in a sentence or two.
    static func about(_ tutor: String) -> String {
        switch tutor {
        case "explain":
            return "Claude Code’s Explanatory style: it does the work and adds short notes on why it made its choices. Replies are longer, so tasks use more tokens."
        case "teach":
            return "Claude Code’s Learning style: it also leaves small parts for you to write, marked TODO(human), and waits for you. Pick it when you can edit code; otherwise start with Explain."
        default:
            return "Agents do the work and say what they did, as usual."
        }
    }
}

// MARK: Alerts

/// Raffi's report as the Alerts tab reads it (op raphael): what he
/// found of macOS's own alerts, and what you can do about each.
struct RaphaelReport: Decodable, Equatable {
    struct Finding: Decodable, Identifiable, Equatable {
        var id: String
        var area: String
        var level: String
        var text: String
        var advice: String?
        var evidence: [String]?
        var fix: Fix?
    }

    struct Fix: Decodable, Equatable {
        var label: String
        var run: [String]
        var about: String
        var undo: String?
    }

    var on: Bool
    var checking: Bool
    var checked: Date?
    var findings: [Finding]
    var fine: [String]
    var fixing: String?
}

struct RaphaelArgs: Encodable {
    var check: Bool?
    var fix: String?
    var ok: Bool?
    /// A tell the app showed (Tell), which no header then carries.
    var told: String?
}

/// macOS's own notices about the app's work (DESIGN §4.11): the style
/// of two kinds that System Settings doesn't let you change, ways into
/// System Settings that don't crash it, and what Raffi found of the alerts
/// and the access macOS asked for in the app's name.
@MainActor
private struct AlertsSettings: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel
    @State private var report: RaphaelReport?
    /// A fix waiting for your OK.
    @State private var asking: RaphaelReport.Finding?
    /// Why the core turned the last ask down.
    @State private var problem: String?

    /// System Settings' panes, by the links macOS opens them with.
    static let loginItems = URL(string: "x-apple.systempreferences:com.apple.LoginItems-Settings.extension")!
    static let fullDiskAccess = URL(string: "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_AllFiles")!

    var body: some View {
        WithConfig(model: model) { c in
            SettingsForm(model: model) {
                if let a = c.alerts {
                    Section {
                        style("Background Items Added", a.background, "alerts.background") { $0.alerts?.background = $1 }
                        style("Privacy & Security notices", a.privacy, "alerts.privacy") { $0.alerts?.privacy = $1 }
                    } header: {
                        Text("macOS’s own alerts")
                    } footer: {
                        footnote("macOS shows these until you close each one, and System Settings › Notifications doesn’t list them, so their style is set here. Background Items Added comes each time a program is set to start by itself; Privacy & Security’s say an app was kept from changing other apps, and the like. \(Brand.name) keeps your choice, and puts it back should macOS change it. Notices on screen close as macOS takes a change; they stay in Notification Center.")
                    }
                } else {
                    Section {
                        Text("This \(Brand.name)’s core is older than these settings. Install the new build to set them here.")
                            .foregroundStyle(.secondary)
                    }
                }
                Section {
                    HStack {
                        Button("Open Login Items") { NSWorkspace.shared.open(Self.loginItems) }
                        Button("Open Full Disk Access") { NSWorkspace.shared.open(Self.fullDiskAccess) }
                    }
                } header: {
                    Text("System Settings")
                } footer: {
                    footnote("On some versions of macOS, Login Items crashes when it opens from a Background Items Added alert, and shows an error: close the alert and open it here. \(Brand.name)’s own item there is \(Brand.slug)-lid, the check that turns the Mac’s sleep back on when no core keeps it off. Agents run their tools in \(Brand.name)’s name, so macOS asks you, for \(Brand.name), when one reaches for a folder it guards: Full Disk Access for \(Brand.name) answers them all at once.")
                }
                Section {
                    if let r = report {
                        let found = r.findings.filter { $0.area == "alerts" }
                        if found.isEmpty && !r.checking {
                            Text(r.checked == nil ? "\(Brand.raffi) hasn’t looked yet." : "Nothing to see to.").foregroundStyle(.secondary)
                        }
                        ForEach(found) { f in row(f, fixing: r.fixing == f.id) }
                        HStack {
                            if r.checking {
                                ProgressView().controlSize(.small)
                                Text("\(Brand.raffi) is looking over your Mac…").foregroundStyle(.secondary)
                            } else {
                                Button("Look again") { send(RaphaelArgs(check: true)) }
                                if let at = r.checked {
                                    Text("Looked at \(at.formatted(date: .omitted, time: .shortened))").foregroundStyle(.secondary)
                                }
                            }
                        }
                    } else {
                        ProgressView()
                    }
                    if let p = problem {
                        Label(p, systemImage: "exclamationmark.triangle").foregroundStyle(Theme.needs).textSelection(.enabled)
                    }
                } header: {
                    Text("What \(Brand.raffi) found")
                } footer: {
                    footnote("\(Brand.raffi), the arch agent who heals, reads what macOS said in its log in the last two hours: the alerts it showed and the access it asked you for in \(Brand.name)’s name. \(Brand.raffi) also checks how \(Brand.name) is signed: macOS forgets what you allowed a build signed ad hoc.")
                }
            }
        }
        // What a fix will run, and your OK to it.
        .alert(asking?.fix?.label ?? "", isPresented: Binding(get: { asking != nil }, set: { if !$0 { asking = nil } }), presenting: asking) { f in
            Button(f.fix?.label ?? "OK") { send(RaphaelArgs(fix: f.id, ok: true)) }
            Button("Cancel", role: .cancel) {}
        } message: { f in
            Text(Self.ask(f.fix))
        }
        // What he found changes as he looks: read it again while the tab shows.
        .task {
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(nanoseconds: 5_000_000_000)
            }
        }
    }

    /// A picker for one of macOS's alerts.
    private func style(_ title: String, _ value: String, _ key: String, _ apply: @escaping (inout CoreConfig, String) -> Void) -> some View {
        Picker(title, selection: model.binding(value, key, apply)) {
            Text("As macOS has them").tag("")
            Text("Go by themselves (banners)").tag("banners")
            Text("Stay until I close them (alerts)").tag("alerts")
        }
    }

    /// One finding: a mark for how it stands, the line, his advice, and
    /// his fix.
    private func row(_ f: RaphaelReport.Finding, fixing: Bool) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Image(systemName: f.level == "warn" ? "exclamationmark.triangle" : "info.circle")
                .foregroundStyle(f.level == "warn" ? Color.orange : Color.secondary)
                .accessibilityLabel(f.level == "warn" ? "Needs care" : "Worth a look")
            VStack(alignment: .leading, spacing: 4) {
                Text(f.text).fixedSize(horizontal: false, vertical: true)
                if let a = f.advice, !a.isEmpty {
                    Text(a).font(.callout).foregroundStyle(.secondary)
                        .fixedSize(horizontal: false, vertical: true)
                        .textSelection(.enabled)
                }
                if let x = f.fix {
                    Button(fixing ? "Working on it…" : x.label + "…") { asking = f }
                        .controlSize(.small)
                        .disabled(fixing)
                }
            }
        }
        .padding(.vertical, 2)
    }

    /// What you read before you say OK to a fix: what it runs, what it does
    /// and how to undo it.
    static func ask(_ x: RaphaelReport.Fix?) -> String {
        guard let x else { return "" }
        var s = "\(Brand.raffi) will run:\n" + x.run.map { "    " + $0 }.joined(separator: "\n") + "\n\n" + x.about
        if let u = x.undo, !u.isEmpty { s += "\n\nTo undo it: " + u }
        return s
    }

    private func load() async {
        guard case .online = store.link else { return }
        if let r = try? await store.client.call("raphael", RaphaelArgs(), timeout: 5, as: RaphaelReport.self), r != report {
            report = r
        }
    }

    private func send(_ args: RaphaelArgs) {
        Task {
            do {
                report = try await store.client.call("raphael", args, timeout: 10, as: RaphaelReport.self)
                problem = nil
            } catch {
                problem = error.localizedDescription
            }
        }
    }
}

private struct RepoSettings: View {
    @ObservedObject var model: SettingsModel

    var body: some View {
        WithConfig(model: model) { c in
            SettingsForm(model: model) {
                Section {
                    ForEach(c.repos.roots, id: \.self) { root in
                        row(icon: "folder", root, nil) {
                            model.bind(c, \.repos.roots, "repos.roots").wrappedValue = c.repos.roots.filter { $0 != root }
                        }
                    }
                    Button("Add a Folder…") {
                        if let path = chooseFolder("\(Brand.name) looks for git repos up to two levels under this folder."), !c.repos.roots.contains(path) {
                            model.bind(c, \.repos.roots, "repos.roots").wrappedValue = c.repos.roots + [path]
                        }
                    }
                } header: {
                    Text("Where @repo looks")
                } footer: {
                    footnote("Every git repo up to two levels under these folders answers to @ and its folder’s name.")
                }
                Section {
                    ForEach(c.repos.aliases.keys.sorted(), id: \.self) { name in
                        row(icon: "at", name, c.repos.aliases[name]) {
                            var a = c.repos.aliases
                            a[name] = nil
                            model.bind(c, \.repos.aliases, "repos.aliases").wrappedValue = a
                        }
                    }
                    Button("Add a Repo…") {
                        if let path = chooseFolder("@ and this folder’s name will find this repo.") {
                            var a = c.repos.aliases
                            a[Self.freeName(for: path, in: a)] = path
                            model.bind(c, \.repos.aliases, "repos.aliases").wrappedValue = a
                        }
                    }
                } header: {
                    Text("Names")
                } footer: {
                    footnote("A name here wins over a repo of that name under the folders above.")
                }
                Section {
                    CommitField(title: "Branch names start with", prompt: "\(Brand.slug)/", value: model.bind(c, \.worktree.branchPrefix, "worktree.branch_prefix"))
                    CommitField(title: "New branches start from", prompt: "the land branch, else HEAD", value: model.bind(c, \.worktree.base, "worktree.base"))
                    Toggle("Check out submodules", isOn: model.bind(c, \.worktree.submodules, "worktree.submodules"))
                } header: {
                    Text("Worktrees")
                } footer: {
                    footnote("A task in a repo works in a worktree of its own, on a new branch, so tasks never trip over each other.")
                }
            }
        }
    }

    private func row(icon: String, _ title: String, _ detail: String?, remove: @escaping () -> Void) -> some View {
        HStack {
            Image(systemName: icon).foregroundStyle(Theme.muted)
            Text(title).fontWeight(detail == nil ? .regular : .semibold)
            if let detail { Text(detail).foregroundStyle(.secondary).lineLimit(1).truncationMode(.middle) }
            Spacer()
            Button(action: remove) { Image(systemName: "minus.circle") }
                .buttonStyle(.borderless)
                .help("Remove")
                .accessibilityLabel("Remove \(title)")
        }
    }

    /// A folder, as a ~/ path when it is under the home folder.
    private func chooseFolder(_ message: String) -> String? {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        panel.prompt = "Add"
        panel.message = message
        guard panel.runModal() == .OK, let url = panel.url else { return nil }
        return (url.path as NSString).abbreviatingWithTildeInPath
    }

    /// The folder's name as a repo's name, numbered when taken: letters,
    /// digits, '.', '_' and '-', starting with a letter or digit.
    static func freeName(for path: String, in taken: [String: String]) -> String {
        var base = String((path as NSString).lastPathComponent.map { $0.isASCII && ($0.isLetter || $0.isNumber || ".-_".contains($0)) ? $0 : "-" })
        while let f = base.first, !(f.isLetter || f.isNumber) { base.removeFirst() }
        if base.isEmpty { base = "repo" }
        var name = base, n = 1
        while taken[name] != nil {
            n += 1
            name = "\(base)-\(n)"
        }
        return name
    }
}

// MARK: Arch agents

/// Irie's arch agents (DESIGN §4.11), as the core lists them (op arch): each
/// one's icon, name and work, what he does now, what you can do with him,
/// and his settings, drawn by their kind. The app knows none of them by
/// name, so a new arch agent shows here with no change to the app.
@MainActor
private struct ArchSettings: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel
    /// An action that asks first, waiting for your OK.
    @State private var asking: ArchAction?

    var body: some View {
        WithConfig(model: model) { _ in
            if store.archAgents.isEmpty {
                ContentUnavailableView("This \(Brand.name) has no arch agents yet", systemImage: "shield.lefthalf.filled",
                                       description: Text("Install a newer build to meet them here."))
            } else {
                SettingsForm(model: model) {
                    ForEach(store.archAgents) { a in sections(a) }
                }
            }
        }
        // What an action that asks first will do, and your OK to it.
        .alert(asking?.label ?? "", isPresented: Binding(get: { asking != nil }, set: { if !$0 { asking = nil } }), presenting: asking) { x in
            Button(x.label) { store.archAction(x, ok: true) }
            Button("Cancel", role: .cancel) {}
        } message: { x in
            Text(x.ask ?? "")
        }
        // What each does changes as you work: read it again while the tab shows.
        .task {
            while !Task.isCancelled {
                await store.loadArch()
                try? await Task.sleep(nanoseconds: 5_000_000_000)
            }
        }
    }

    /// An arch agent's sections: what he does and his switches, then one for
    /// each list of his.
    @ViewBuilder
    private func sections(_ a: ArchAgent) -> some View {
        Section {
            if let s = a.status, !s.isEmpty {
                Text(s).foregroundStyle(.secondary)
            }
            if let actions = a.actions, !actions.isEmpty {
                HStack {
                    ForEach(actions, id: \.label) { x in
                        Button(x.label) { act(x) }
                    }
                }
            }
            ForEach(Array((a.items ?? []).enumerated()), id: \.offset) { _, it in
                ArchItemRow(item: it, act: act)
            }
            ForEach((a.settings ?? []).filter { $0.kind != "lines" }, id: \.key) { s in control(a, s) }
        } header: {
            Text(a.heading)
        } footer: {
            footnote(a.about)
        }
        ForEach((a.settings ?? []).filter { $0.kind == "lines" }, id: \.key) { s in
            Section {
                LineList(lines: s.value?.strings ?? [], prompt: "Add a line") {
                    store.setArch(a.name, s.key, .array($0.map { .string($0) }))
                }
            } header: {
                ListHeader(title: s.label, reset: { store.resetArch(s.key) })
            } footer: {
                if let h = s.help { footnote(h) }
            }
            .disabled(!a.on)
        }
    }

    /// Does what an action offers, once you said OK when it asks first.
    private func act(_ x: ArchAction) {
        if x.ask != nil {
            asking = x
        } else {
            store.archAction(x)
        }
    }

    /// One setting, drawn by its kind.
    @ViewBuilder
    private func control(_ a: ArchAgent, _ s: ArchSetting) -> some View {
        switch s.kind {
        case "bool":
            Toggle(s.label, isOn: Binding(get: { s.value?.bool ?? false }, set: { store.setArch(a.name, s.key, .bool($0)) }))
                .help(s.help ?? "")
        case "duration":
            CommitField(title: s.label, prompt: "such as 5m", value: Binding(get: { s.value?.string ?? "" }, set: { store.setArch(a.name, s.key, .string($0)) }))
                .help(s.help ?? "")
        case "number":
            CommitField(title: s.label, prompt: "a number", value: Binding(get: { s.value?.number.map { String(format: "%g", $0) } ?? "" }, set: { v in
                if let n = Double(v) { store.setArch(a.name, s.key, .number(n)) }
            }))
            .help(s.help ?? "")
        default:
            EmptyView()
        }
    }
}

/// One thing an arch agent found or holds: a mark for how it stands, the
/// line, his advice beneath, and what you can do about it.
private struct ArchItemRow: View {
    let item: ArchItem
    let act: @MainActor (ArchAction) -> Void

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Image(systemName: symbol)
                .foregroundStyle(tint)
                .accessibilityLabel(item.level == "warn" ? "Needs care" : item.level == "ok" ? "Well" : "Worth a look")
            VStack(alignment: .leading, spacing: 4) {
                Text(item.text)
                    .fixedSize(horizontal: false, vertical: true)
                if let d = item.detail, !d.isEmpty {
                    Text(d)
                        .font(.callout)
                        .foregroundStyle(.secondary)
                        .fixedSize(horizontal: false, vertical: true)
                        .textSelection(.enabled)
                }
                if let xs = item.actions, !xs.isEmpty {
                    HStack {
                        ForEach(xs, id: \.label) { x in
                            Button(x.ask != nil ? x.label + "…" : x.label) { act(x) }
                                .controlSize(.small)
                        }
                    }
                }
            }
        }
        .padding(.vertical, 2)
    }

    private var symbol: String {
        switch item.level {
        case "warn": "exclamationmark.triangle"
        case "ok": "checkmark.circle"
        default: "info.circle"
        }
    }

    private var tint: Color {
        switch item.level {
        case "warn": .orange
        case "ok": .green
        default: .secondary
        }
    }
}

// MARK: Trod bot

/// The trod bot (DESIGN §4.10): when it works, how far it goes, how much of
/// the plan it may use, and the rules and guidelines every agent it keeps
/// going is given. Setting it up is writing those.
@MainActor
private struct TrodSettings: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel

    private static let aways = ["0s", "5m", "15m", "30m", "1h"]
    private static let retries = ["5m", "10m", "15m", "30m", "1h"]
    private static let withins = ["12h", "24h", "48h", "0s"]

    var body: some View {
        WithConfig(model: model) { c in
            if let t = c.trod {
                form(t)
            } else {
                ContentUnavailableView("This \(Brand.name) has no trod bot yet", systemImage: "moon.stars",
                                       description: Text("Install a newer build to keep sessions going at night."))
            }
        }
    }

    /// A binding to one of the bot's settings.
    private func bind<V: SettingType>(_ t: CoreConfig.Trod, _ path: WritableKeyPath<CoreConfig.Trod, V>, _ key: String) -> Binding<V> {
        model.binding(t[keyPath: path], "trod." + key) { $0.trod?[keyPath: path] = $1 }
    }

    private func form(_ t: CoreConfig.Trod) -> some View {
        SettingsForm(model: model) {
            Section {
                Toggle("Keep sessions going while you’re away at night", isOn: bind(t, \.on, "on"))
                DatePicker("From", selection: clock(bind(t, \.start, "start")), displayedComponents: .hourAndMinute)
                DatePicker("Until", selection: clock(bind(t, \.end, "end")), displayedComponents: .hourAndMinute)
                Picker("Once you’ve been away for", selection: bind(t, \.away, "away")) {
                    ForEach(Self.choices(Self.aways, t.away), id: \.self) { d in
                        Text(d == "0s" ? "No wait" : GeneralSettings.spoken(d)).tag(d)
                    }
                }
                LabeledContent("Or now, while you watch") {
                    Button(store.trod?.hand == true ? "Stop" : "Start Now") { store.setTrod(store.trod?.hand != true) }
                        .disabled(!store.canTrod)
                }
            } header: {
                Text("Trod bot")
            } footer: {
                footnote("While your Mac has had no keyboard or mouse for that long, it tells an agent that asks you something to decide for itself, and sends on a turn an API error stopped and a task that isn’t through. It never answers in your name or approves a permission. A session you park or freeze is left alone. Started now, it works while you watch, until no session has work left or your plan is as full as below. Its boot print marks each card it sends on.\(t.start == t.end ? " The same time for both is around the clock." : "")")
            }
            .disabled(false)
            Section {
                Toggle("Tell agents that ask you something to decide", isOn: bind(t, \.questions, "questions"))
                LabeledContent("Send one session on") {
                    Stepper(value: bind(t, \.nudges, "nudges"), in: 0...30) {
                        Text(t.nudges == 0 ? "Never" : t.nudges == 1 ? "Once a night" : "Up to \(t.nudges) times a night")
                    }
                }
                Picker("Before it tries again, wait", selection: bind(t, \.retry, "retry")) {
                    ForEach(Self.choices(Self.retries, t.retry), id: \.self) { d in Text(GeneralSettings.spoken(d)).tag(d) }
                }
                Picker("Keep going sessions that stopped", selection: bind(t, \.within, "within")) {
                    ForEach(Self.choices(Self.withins, t.within), id: \.self) { d in
                        Text(d == "0s" ? "However long ago" : "In the last " + GeneralSettings.spoken(d)).tag(d)
                    }
                }
                LabeledContent("Sessions working at once") {
                    Stepper(value: bind(t, \.maxWorking, "max_working"), in: 0...20) {
                        Text(t.maxWorking == 0 ? "No limit" : "Up to \(t.maxWorking)")
                    }
                }
                Toggle("Keep the Mac awake while sessions have work left", isOn: bind(t, \.keepAwake, "keep_awake"))
            } header: {
                Text("How far it goes")
            } footer: {
                footnote("The display may still sleep, and a MacBook with its lid closed sleeps anyway.")
            }
            .disabled(!t.on)
            Section {
                LabeledContent("Stop at") {
                    Stepper(value: bind(t, \.maxPlanUse, "max_plan_use"), in: 5...100, step: 5) {
                        Text("\(Int(t.maxPlanUse))% of your plan").monospacedDigit()
                    }
                }
            } header: {
                Text("Your plan")
            } footer: {
                footnote("Once your plan’s five hours or its week are this full, it sends nothing on. Once the week is, it also lets the Mac sleep and freezes the sessions that would still use it, so nothing goes over your weekly allotment. It thaws them if the week resets before morning.")
            }
            .disabled(!t.on)
            Section {
                LineList(lines: t.rules, prompt: "Add a rule, such as “Never touch production.”") {
                    bind(t, \.rules, "rules").wrappedValue = $0
                }
            } header: {
                ListHeader(title: "Rules", reset: { model.reset("trod.rules") })
            } footer: {
                footnote("Every agent the trod bot keeps going must follow these. Each message also tells it to leave you only what needs you, such as a login or a permission prompt.")
            }
            Section {
                LineList(lines: t.guidelines, prompt: "Add a guideline, such as “Prefer the smallest change.”") {
                    bind(t, \.guidelines, "guidelines").wrappedValue = $0
                }
            } header: {
                ListHeader(title: "Guidelines", reset: { model.reset("trod.guidelines") })
            } footer: {
                footnote("What those agents weigh when they decide while you’re away.")
            }
        }
    }

    /// A list's choices, with the value in effect when it is not one of them.
    private static func choices(_ list: [String], _ value: String) -> [String] {
        list.contains(value) ? list : list + [value]
    }

    /// A time of day such as "23:00" as a date today, for a picker; set, it
    /// writes the time back the same way.
    private func clock(_ value: Binding<String>) -> Binding<Date> {
        Binding(get: {
            let parts = value.wrappedValue.split(separator: ":").compactMap { Int($0) }
            let cal = Calendar.current
            return cal.date(bySettingHour: parts.first ?? 0, minute: parts.count > 1 ? parts[1] : 0, second: 0, of: Date()) ?? Date()
        }, set: { d in
            let c = Calendar.current.dateComponents([.hour, .minute], from: d)
            value.wrappedValue = String(format: "%02d:%02d", c.hour ?? 0, c.minute ?? 0)
        })
    }
}

/// A list's header, with a way back to the built-in list.
private struct ListHeader: View {
    let title: String
    let reset: () -> Void

    var body: some View {
        HStack {
            Text(title)
            Spacer()
            Button("Restore Defaults", action: reset)
                .buttonStyle(.borderless)
                .foregroundStyle(Theme.accent)
                .font(.callout)
        }
    }
}

/// A list of one-line settings, such as the trod bot's rules: each row
/// edits one in place and can remove it, and a last row adds one.
private struct LineList: View {
    let lines: [String]
    let prompt: String
    let change: ([String]) -> Void
    @State private var adding = ""

    var body: some View {
        ForEach(Array(lines.enumerated()), id: \.offset) { i, line in
            HStack(alignment: .firstTextBaseline) {
                Text("\(i + 1).")
                    .foregroundStyle(.secondary)
                    .monospacedDigit()
                LineField(value: line) { new in
                    var l = lines
                    if new.isEmpty { l.remove(at: i) } else { l[i] = new }
                    change(l)
                }
                Button {
                    var l = lines
                    l.remove(at: i)
                    change(l)
                } label: {
                    Image(systemName: "minus.circle")
                }
                .buttonStyle(.borderless)
                .help("Remove")
                .accessibilityLabel("Remove \(line)")
            }
        }
        HStack(alignment: .firstTextBaseline) {
            Image(systemName: "plus.circle").foregroundStyle(Theme.muted)
            TextField("", text: $adding, prompt: Text(prompt), axis: .vertical)
                .labelsHidden()
                .onSubmit(add)
        }
    }

    private func add() {
        let t = LineField.oneLine(adding)
        guard !t.isEmpty else { return }
        change(lines + [t])
        adding = ""
    }
}

/// One line of a LineList: it wraps to show a long line whole, and is sent
/// on Return or when it loses the keyboard, as one line.
private struct LineField: View {
    let value: String
    let commit: (String) -> Void
    @State private var text = ""
    @FocusState private var focused: Bool

    var body: some View {
        TextField("", text: $text, axis: .vertical)
            .labelsHidden()
            // A line may be 400 characters, which wraps to five lines at
            // the window's width.
            .lineLimit(1...6)
            .focused($focused)
            .onAppear { text = value }
            .onChange(of: value) { text = value }
            .onSubmit(send)
            .onChange(of: focused) { if !focused { send() } }
    }

    private func send() {
        let t = Self.oneLine(text)
        if t != value { commit(t) }
    }

    /// The text on one line, as each rule must be.
    static func oneLine(_ s: String) -> String {
        s.components(separatedBy: .newlines).map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }.joined(separator: " ")
    }
}

// MARK: Plugins

/// Settings › Plugins: Irie's plugins, each with its switch, and each part
/// with how far it is set up on the core's machine, its own switch and what
/// sets it up (DESIGN §4.17). The core says how each part stands and which
/// key a switch takes; this draws it, and sends a set-up's words to the
/// task bar's core like any other words.
@MainActor
private struct PluginSettings: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel

    var body: some View {
        if let all = model.plugins {
            SettingsForm(model: model) {
                // Your bundles first: one switch for several plugins.
                ForEach(model.bundles) { b in
                    BundleSection(bundle: b, plugins: all, model: model)
                }
                ForEach(all) { p in
                    Section {
                        if let problem = p.problem {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(p.title).font(.headline)
                                Text(problem).font(.callout).foregroundStyle(Theme.needs)
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                        } else {
                            Toggle(isOn: Binding(get: { p.on }, set: { model.setPlugin(p.name, on: $0) })) {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(p.title).font(.headline)
                                    Text(p.summary).font(.callout).foregroundStyle(.secondary)
                                        .fixedSize(horizontal: false, vertical: true)
                                }
                            }
                        }
                        ForEach(p.parts) { x in
                            PluginPartRow(plugin: p, part: x, model: model) { words in
                                Task { _ = await store.input(words) }
                            }
                        }
                    } header: {
                        Text(p.manifest == nil ? "\(p.title) plugin" : "\(p.title) plugin, yours")
                    } footer: {
                        HStack(alignment: .firstTextBaseline) {
                            if let manifest = p.manifest {
                                ManifestNote(path: manifest, what: "this plugin")
                            } else {
                                footnote("Each part has a switch of its own too. With the plugin off, none of its parts runs, whatever its own switch says.")
                            }
                            if p.on, let setup = p.setup {
                                Button("Set Up Each Part…") { Task { _ = await store.input(setup) } }
                                    .help("Starts \(setup): a terminal that asks before it installs or changes anything")
                            }
                        }
                    }
                }
                ConfigFileSection(path: model.path)
            }
        } else if case .online = store.link {
            ContentUnavailableView("This \(Brand.name) has no plugins yet", systemImage: "puzzlepiece.extension",
                                   description: Text("Install a newer build to see them here."))
        } else {
            ProgressView()
        }
    }
}

/// A bundle (docs/proposals/plugin-panes.md): its one switch, which turns
/// each of its plugins on or off, and a row for each, with how it stands.
/// The switch shows on only while all of them are, and says how many are
/// when some are.
@MainActor
private struct BundleSection: View {
    let bundle: BundleInfo
    let plugins: [PluginInfo]
    @ObservedObject var model: SettingsModel

    var body: some View {
        Section {
            if let problem = bundle.problem {
                VStack(alignment: .leading, spacing: 2) {
                    Text(bundle.title).font(.headline)
                    Text(problem).font(.callout).foregroundStyle(Theme.needs)
                        .fixedSize(horizontal: false, vertical: true)
                        .textSelection(.enabled)
                }
            } else {
                Toggle(isOn: Binding(get: { bundle.state == "on" }, set: { model.setBundle(bundle.name, on: $0) })) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(bundle.title).font(.headline)
                        Text(bundle.summary.isEmpty ? "One switch for \(bundle.list)." : bundle.summary)
                            .font(.callout).foregroundStyle(.secondary)
                            .fixedSize(horizontal: false, vertical: true)
                        if bundle.state == "some" {
                            Text("Now \(bundle.stateWords): the switch turns the rest on.")
                                .font(.callout).foregroundStyle(.secondary)
                        }
                    }
                }
                ForEach(bundle.plugins) { m in
                    HStack(alignment: .firstTextBaseline, spacing: 10) {
                        Text(PluginPartRow.glyph(m.state))
                            .font(.body.weight(.semibold))
                            .foregroundStyle(PluginPartRow.color(m.state))
                            .frame(width: 14)
                            .accessibilityHidden(true)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(m.title)
                                .foregroundStyle(m.on ? .primary : .secondary)
                            Text(m.detail)
                                .font(.callout)
                                .foregroundStyle(m.state == "needs" || m.state == "missing" ? Theme.needs : .secondary)
                                .fixedSize(horizontal: false, vertical: true)
                                .textSelection(.enabled)
                        }
                        Spacer(minLength: 8)
                        Text(source(m))
                            .font(.callout)
                            .foregroundStyle(.secondary)
                    }
                    .accessibilityElement(children: .combine)
                    .accessibilityLabel("\(m.title), \(m.on ? "on" : "off"). \(m.detail)")
                }
            }
        } header: {
            Text("\(bundle.title) bundle")
        } footer: {
            ManifestNote(path: bundle.manifest, what: "this bundle", more: bundle.problem == nil
                ? "The switch turns each of them on or off; each keeps its own switch below too. Add one to the bundle with a line in its plugins."
                : nil)
        }
    }

    /// Where a plugin or part comes from, as its plugin's name.
    private func source(_ m: BundleInfo.Member) -> String {
        guard m.part != nil, let p = plugins.first(where: { $0.name == m.plugin }) else { return "" }
        return "\(p.title) plugin"
    }
}

/// Where a plugin or bundle of your own comes from, with a button that opens
/// its manifest.
@MainActor
private struct ManifestNote: View {
    let path: String
    let what: String
    var more: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let more { footnote(more) }
            HStack(alignment: .firstTextBaseline) {
                footnote("From \((path as NSString).abbreviatingWithTildeInPath), a manifest of yours: \(Brand.name) reads it and runs nothing from it.")
                Button("Open Manifest") { NSWorkspace.shared.open(URL(fileURLWithPath: path)) }
                    .help("Opens \((path as NSString).lastPathComponent), which says what \(what) brings")
            }
        }
    }
}

/// One part of a plugin: its state as a glyph and a sentence, its switch,
/// and a button for its words: Set Up… when they set it up, Start <part>…
/// when they start a session.
@MainActor
private struct PluginPartRow: View {
    let plugin: PluginInfo
    let part: PluginInfo.Part
    @ObservedObject var model: SettingsModel
    let run: (String) -> Void

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Text(Self.glyph(part.state))
                .font(.body.weight(.semibold))
                .foregroundStyle(Self.color(part.state))
                .frame(width: 14)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                Text(part.title)
                    .foregroundStyle(plugin.on && part.state != "held" ? .primary : .secondary)
                Text(part.detail)
                    .font(.callout)
                    .foregroundStyle(part.state == "needs" ? Theme.needs : .secondary)
                    .fixedSize(horizontal: false, vertical: true)
                    .textSelection(.enabled)
            }
            Spacer(minLength: 8)
            // Set Up… for :setup words, and Start <part>… for a word that
            // starts a session, as the Plugins menu has them.
            if let setup = part.setup, plugin.on {
                Button(PluginCommands.setupTitle(part, setup)) { run(setup) }
                    .help("Starts \(setup)")
            }
            // Bitwarden unlocks here too, as in a pane's key.
            if plugin.name == "bitwarden", part.name == "autofill", plugin.on, part.state == "ready" {
                BitwardenLockButton()
            }
            if part.switch != nil {
                Toggle(part.title, isOn: Binding(get: { part.on }, set: { model.setPlugin(plugin.name, part: part.name, on: $0) }))
                    .labelsHidden()
                    .disabled(!plugin.on)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityLabel("\(part.title): \(part.stateWords). \(part.detail)")
    }

    /// Each state has a glyph of its own, so colour never carries it alone:
    /// the same marks as irie plugins prints.
    static func glyph(_ state: String) -> String {
        switch state {
        case "ready": return "●"
        case "needs": return "!"
        case "held": return "○"
        case "missing": return "?"
        default: return "·"
        }
    }

    static func color(_ state: String) -> Color {
        switch state {
        case "ready": return Theme.done
        case "needs", "missing": return Theme.needs
        default: return Theme.muted
        }
    }
}

/// Settings › Tabs: where new sessions go, closing and moving the cards
/// your way (Tabs.swift), and whether ⌘Z asks first (Undo.swift).
@MainActor
private struct TabsSettings: View {
    @Environment(Store.self) private var store
    @ObservedObject var model: SettingsModel
    @AppStorage(CloseFromPointer.defaultsKey) private var closeFromPointer = true
    @AppStorage(UndoConfirm.defaultsKey) private var confirmUndo = true
    @AppStorage(KeyPeek.holdKey) private var peekHold = true

    var body: some View {
        SettingsForm(model: model) {
            Section {
                switch (store.link, model.config) {
                case let (.online, c?):
                    Picker("New sessions go", selection: model.bind(c, \.ui.newTabs, "ui.new_tabs")) {
                        Text("Last in the list").tag("last")
                        Text("First, under Pinned").tag("first")
                        Text("Next to the one that started it").tag("next")
                    }
                default:
                    Picker("New sessions go", selection: .constant("last")) {
                        Text("Last in the list").tag("last")
                    }
                    .disabled(true)
                }
            } header: {
                Text("New sessions")
            } footer: {
                footnote("Next puts a session an agent starts just under that agent’s card, and a task you type just under the card you have selected, as a browser opens a tab beside the one it came from.")
            }
            if case let (.online, c?) = (store.link, model.config) {
                Section {
                    Picker("The strip under the terminal shows", selection: model.bind(c, \.ui.bar, "ui.bar")) {
                        Text("Words of encouragement").tag("cheer")
                        Text("Tips for beginners").tag("tips")
                    }
                } header: {
                    Text("Bottom bar")
                } footer: {
                    footnote("One at a time, a new one every half minute. Tips explain the cards, the keys and the task bar to someone new to \(Brand.name).")
                }
            }
            Section {
                Toggle("Close a card from under the pointer", isOn: $closeFromPointer)
            } header: {
                Text("Closing")
            } footer: {
                footnote("The card under the pointer shows a × in place of its mark, and a middle click closes it. ⌘W closes the selected card, or every card you picked with ⌘-click or ⇧-click. A card’s menu closes the others, those below it, or all finished, and a group’s header closes its group: ⌘Z brings back all that one close took. Pinned cards stay through all of these, and through close when done.")
            }
            Section {
                Toggle("Ask before ⌘Z undoes or ⇧⌘Z redoes", isOn: $confirmUndo)
            } header: {
                Text("Undo")
            } footer: {
                footnote("The question names the step, as Undo Close “api-fix”?, and says when it was taken. Return or the same key again goes ahead, and Esc leaves everything as it is. Edit › Undo, clicked, and a notice’s Undo name their step already, so they take it at once.")
            }
            Section {
                LabeledContent("Move up or down", value: "⌥⌘↑  ⌥⌘↓")
                LabeledContent("To the top or bottom of its group", value: "⇧⌥⌘↑  ⇧⌥⌘↓")
            } header: {
                Text("Moving")
            } footer: {
                footnote("Or drag a card. Dropped across Pinned’s edge it is pinned, and across Parked’s it is parked. Pin to the Top is in a card’s menu and in File; Boost gives a card the machine first and leaves it where it is.")
            }
            Section {
                Toggle("Show what a key held alone does", isOn: $peekHold)
                LabeledContent("The key tree", value: "Fn+X, then keys with fn")
            } header: {
                Text("Keys")
            } footer: {
                footnote("Hold fn, ⌘, ⌃ or ⌥ by itself a moment and the keys that go with it show, those of where you type first: Claude Code’s in its terminal, a code card’s in the card. A chord shows its next keys a moment in: Fn+X for \(Brand.name)’s tree, and Ctrl+X in Claude Code, whose S then sends at once. Fn+, opens these settings and Fn+S a new task. Your own chords go in keys.json, beside your layouts.")
            }
        }
    }
}

// MARK: Controls

/// A section's footnote: quiet, and lined up with the rows above it.
private func footnote(_ text: String) -> some View {
    Text(text)
        .font(.callout)
        .foregroundStyle(.secondary)
        .frame(maxWidth: .infinity, alignment: .leading)
}

/// A text setting, sent when Return is pressed or the field loses the
/// keyboard rather than at each key.
private struct CommitField: View {
    let title: String
    let prompt: String
    @Binding var value: String
    @State private var text = ""
    @FocusState private var focused: Bool

    var body: some View {
        TextField(title, text: $text, prompt: Text(prompt))
            .focused($focused)
            .onAppear { text = value }
            .onChange(of: value) { text = value }
            .onSubmit(commit)
            .onChange(of: focused) { if !focused { commit() } }
    }

    private func commit() {
        let t = text.trimmingCharacters(in: .whitespaces)
        if t != value { value = t }
    }
}
