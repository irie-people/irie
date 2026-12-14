import SwiftUI

/// The new-task sheet (⌘N): where the task runs, whether it gets its own
/// worktree, which agent runs it and on which model, and the task itself.
/// The @repo and +agent words in the text still work, and win over the
/// menus, as in the task bar (DESIGN §4.2). ⌘Return starts it; the repo
/// chosen here is the task bar's from then on.
@MainActor
struct NewTaskSheet: View {
    @Environment(Store.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    /// A repo's name or a folder's path; empty for a new scratch folder.
    @State private var repo = ""
    @State private var worktree = true
    /// An agent's name; empty for the default profile.
    @State private var agent = ""
    /// A model alias or name; empty for the agent's own.
    @State private var model = ""
    /// off, explain or teach; empty for learn.tutor's (docs/proposals/learning.md).
    @State private var tutor = ""
    @FocusState private var textFocused: Bool

    /// The aliases Claude Code's `--model` takes for its latest models, and
    /// Fable 5.2 by its full name. `fable` is Fable 5.2 on the Anthropic
    /// API, but Fable 5 through a Claude apps gateway, and the model
    /// `ANTHROPIC_DEFAULT_FABLE_MODEL` names wherever that is set.
    private static let models = [("Fable", "fable"), ("Fable 5.2", "claude-fable-5-2"), ("Opus", "opus"), ("Sonnet", "sonnet")]

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack(spacing: 8) {
                SunMark().frame(width: 22, height: 22)
                Text("New task").font(Theme.font(18, .heavy)).foregroundStyle(Theme.ink)
            }
            Grid(alignment: .leading, horizontalSpacing: 12, verticalSpacing: 12) {
                GridRow {
                    label("Repo")
                    HStack(spacing: 10) {
                        Picker("Repo", selection: $repo) {
                            Text("Not in a repo").tag("")
                            ForEach(repoChoices, id: \.self) { r in Text(r.repoLabel).tag(r) }
                        }
                        .labelsHidden()
                        .frame(maxWidth: 200)
                        Button("Folder…") { chooseFolder() }
                        Toggle("Its own worktree", isOn: $worktree)
                            .disabled(repo.isEmpty)
                            .help("Off runs it in the repo's own checkout, as @repo! does")
                    }
                }
                GridRow {
                    label("Agent")
                    Picker("Agent", selection: agentChoice) {
                        Text("The default agent").tag("")
                        ForEach(store.agents) { a in
                            Text(a.note.isEmpty ? a.name : "\(a.name) · \(a.note)").tag(a.name)
                        }
                        // Every local model shows: those no task can run on
                        // apart, with why, never to be picked (DESIGN §6.3).
                        if !store.unrunnable.isEmpty {
                            Section("Can’t run a task") {
                                ForEach(store.unrunnable) { a in
                                    Text("\(a.name) · \(a.note)").tag(a.name).disabled(true)
                                }
                            }
                        }
                    }
                    .labelsHidden()
                    .frame(maxWidth: 360)
                }
                GridRow {
                    label("Model")
                    Picker("Model", selection: $model) {
                        Text("The agent's own").tag("")
                        ForEach(Self.models, id: \.1) { m in Text(m.0).tag(m.1) }
                    }
                    .labelsHidden()
                    .frame(maxWidth: 200)
                    .disabled(!modelApplies)
                    .help(modelApplies ? "Runs this task on that model. Fable, Opus and Sonnet are the latest of each." : "This agent picks its own model")
                }
                if store.canTutor {
                    GridRow {
                        label("Tutor")
                        Picker("Tutor", selection: $tutor) {
                            Text("As in Settings").tag("")
                            Text("Off").tag("off")
                            Text("Explain as it goes").tag("explain")
                            Text("Teach me").tag("teach")
                        }
                        .labelsHidden()
                        .frame(maxWidth: 200)
                        .help("Explain adds notes on why it does what it does; Teach also leaves parts for you to write. Both make longer replies.")
                    }
                }
            }
            .font(Theme.font(13))
            VStack(alignment: .leading, spacing: 6) {
                TextEditor(text: $text)
                    .font(Theme.font(14))
                    .foregroundStyle(Theme.ink)
                    .scrollContentBackground(.hidden)
                    .padding(8)
                    .frame(minHeight: 130)
                    .background(RoundedRectangle(cornerRadius: Theme.radius, style: .continuous).fill(Theme.field))
                    .overlay(RoundedRectangle(cornerRadius: Theme.radius, style: .continuous)
                        .strokeBorder(textFocused ? Theme.accent : Theme.edge, lineWidth: textFocused ? 1.5 : 1))
                    .focused($textFocused)
                    .accessibilityLabel("The task")
                Text("What should we work on? @repo, +agent, +explain and +teach words in the text win over the menus.")
                    .font(Theme.font(11.5))
                    .foregroundStyle(Theme.muted)
            }
            HStack {
                if let n = store.notice, n.isError {
                    Text(n.text).font(Theme.font(12, .semibold)).foregroundStyle(Theme.needs).lineLimit(2)
                }
                Spacer()
                Button("Cancel") { dismiss() }
                    .keyboardShortcut(.cancelAction)
                Button(store.spawning ? "Starting…" : "Start") { start() }
                    .keyboardShortcut(.return, modifiers: .command)
                    .buttonStyle(.borderedProminent)
                    .disabled(text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || store.spawning)
                    .help("Start (⌘Return)")
            }
        }
        .padding(22)
        .frame(width: 560)
        .background(Theme.sidebar)
        .tint(Theme.accent)
        .onAppear {
            repo = store.taskRepo ?? ""
            textFocused = true
            store.loadChoices()
        }
    }

    private func label(_ s: String) -> some View {
        Text(s).font(Theme.font(13, .bold)).foregroundStyle(Theme.ink).gridColumnAlignment(.trailing)
    }

    /// The repos the core knows, and the folder chosen, if it is not one.
    private var repoChoices: [String] {
        var out = store.repoNames
        if !repo.isEmpty, !out.contains(repo) { out.insert(repo, at: 0) }
        return out
    }

    /// The agent menu's selection, which never takes a model no task can run
    /// on, should the menu let one be chosen.
    private var agentChoice: Binding<String> {
        Binding(get: { agent }, set: { name in
            if !store.unrunnable.contains(where: { $0.name == name }) { agent = name }
        })
    }

    /// A model applies to a Claude Code profile, and only when the core takes
    /// one for a single task.
    private var modelApplies: Bool {
        store.canPickModel && (agent.isEmpty || store.agents.first { $0.name == agent }?.takesModel != false)
    }

    private func chooseFolder() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.prompt = "Use This Folder"
        panel.message = "The task runs in this folder: a git repo gets its own worktree."
        if panel.runModal() == .OK, let url = panel.url { repo = url.path }
    }

    private func start() {
        let input = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !input.isEmpty, !store.spawning else { return }
        store.dismissNotice()
        Task {
            let ok = await store.input(input, repo: repo.isEmpty ? nil : repo, worktree: worktree,
                                       agent: agent.isEmpty ? nil : agent, model: modelApplies && !model.isEmpty ? model : nil,
                                       tutor: tutor.isEmpty ? nil : tutor)
            if ok {
                store.setTaskRepo(repo.isEmpty ? nil : repo)
                dismiss()
            }
        }
    }
}
