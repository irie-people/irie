import SwiftUI

/// The fork sheet: a session's card menu's “Fork…”, where the fork runs on
/// another agent and model, and what it does first (DESIGN §4.13). The fork
/// carries the session's conversation on from its newest turn, in a worktree
/// of its own; ⌘Return starts it. Only a Claude Code conversation forks, so
/// the agents it offers are the ones that run Claude Code.
@MainActor
struct ForkSheet: View {
    @Environment(Store.self) private var store
    @Environment(\.dismiss) private var dismiss
    let source: Session
    /// An agent's name; empty for the source's own.
    @State private var agent = ""
    /// A model alias or name; empty for the agent's own.
    @State private var model = ""
    @State private var task = ""
    @State private var starting = false
    @FocusState private var taskFocused: Bool

    /// The aliases Claude Code's `--model` takes for its latest models.
    private static let models = [("Fable", "fable"), ("Opus", "opus"), ("Sonnet", "sonnet")]

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack(spacing: 8) {
                SunMark().frame(width: 22, height: 22)
                Text("Fork \(source.name)").font(Theme.font(18, .heavy)).foregroundStyle(Theme.ink).lineLimit(1)
            }
            Text("A new session carries this one's conversation on from its newest turn, in a worktree of its own, to run on another agent and model.")
                .font(Theme.font(12))
                .foregroundStyle(Theme.muted)
            Grid(alignment: .leading, horizontalSpacing: 12, verticalSpacing: 12) {
                GridRow {
                    label("Agent")
                    Picker("Agent", selection: $agent) {
                        Text("The source's own").tag("")
                        ForEach(store.agents) { a in
                            Text(a.note.isEmpty ? a.name : "\(a.name) · \(a.note)").tag(a.name)
                        }
                    }
                    .labelsHidden()
                    .frame(maxWidth: 360)
                    .help("The fork runs on a Claude Code agent; the source's own carries its conversation on as it did")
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
                    .help(modelApplies ? "Runs the fork on the latest model of that name" : "This agent picks its own model")
                }
            }
            .font(Theme.font(13))
            VStack(alignment: .leading, spacing: 6) {
                TextEditor(text: $task)
                    .font(Theme.font(14))
                    .foregroundStyle(Theme.ink)
                    .scrollContentBackground(.hidden)
                    .padding(8)
                    .frame(minHeight: 110)
                    .background(RoundedRectangle(cornerRadius: Theme.radius, style: .continuous).fill(Theme.field))
                    .overlay(RoundedRectangle(cornerRadius: Theme.radius, style: .continuous)
                        .strokeBorder(taskFocused ? Theme.accent : Theme.edge, lineWidth: taskFocused ? 1.5 : 1))
                    .focused($taskFocused)
                    .accessibilityLabel("The fork's first task")
                Text("What should the fork do first? Leave it empty and it waits for you.")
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
                Button(starting ? "Forking…" : "Fork") { start() }
                    .keyboardShortcut(.return, modifiers: .command)
                    .buttonStyle(.borderedProminent)
                    .disabled(starting)
                    .help("Fork (⌘Return)")
            }
        }
        .padding(22)
        .frame(width: 560)
        .background(Theme.sidebar)
        .tint(Theme.accent)
        .onAppear {
            taskFocused = true
            store.loadChoices()
        }
    }

    private func label(_ s: String) -> some View {
        Text(s).font(Theme.font(13, .bold)).foregroundStyle(Theme.ink).gridColumnAlignment(.trailing)
    }

    /// A model applies to a Claude Code profile, and only when the core takes
    /// one for a single fork.
    private var modelApplies: Bool {
        store.canPickModel && (agent.isEmpty || store.agents.first { $0.name == agent }?.takesModel != false)
    }

    private func start() {
        guard !starting else { return }
        starting = true
        store.dismissNotice()
        Task {
            let ok = await store.fork(source, agent: agent.isEmpty ? nil : agent,
                                      model: modelApplies && !model.isEmpty ? model : nil, task: task)
            if ok { dismiss() } else { starting = false }
        }
    }
}