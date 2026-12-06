import Foundation
import SwiftUI

// Under a lead (DESIGN §4.1): a session may go under another of this Mac's
// sessions, its lead, as an orchestrator's agents are its own though each
// is a session of its own. The list draws it under the lead's card, a step
// in, off a rail in the lead's colour, as the lead's helpers are drawn
// under it (SidebarView.swift, CrewTree), and it goes wherever the lead
// goes: pinned, parked, into a group or another space. A session an agent
// starts goes under that agent's session by itself (irie ctl spawn). A
// card's menu puts it under another card or takes it out, and a drag takes
// it anywhere: dropped among another lead's cards, or a step right of the
// card above, it goes under that one, and dropped elsewhere, or a step
// left, it comes out (DropModel.swift). The core keeps who is under whom,
// and its frames say it as each row's lead.

/// The lead op's arguments: Sessions go under session Lead, or with no
/// Lead come out from under their leads; just before session Before of
/// those under it, or just after After, else last.
struct LeadArgs: Encodable {
    var sessions: [String]
    var lead: String?
    var before: String?
    var after: String?
}

struct LeadResult: Decodable {
    var sessions: [String]?
    var steps: Int?
}

/// Who a list draws under whom: each card under a lead drawn in the same
/// list, the lead's own lead above that, and so on, no more than
/// Crew.maxDepth deep. A card whose lead is not in the list, a ring the
/// core would never send included, is drawn where it is.
struct Crew {
    /// How many leads deep a session may be (ipc.MaxLeadDepth).
    static let maxDepth = 4

    /// The cards under each lead, by its id, in the list's order.
    let under: [String: [Session]]
    /// Each card drawn under a lead: its leads, the outermost first.
    let leads: [String: [String]]
    /// The list's cards by id.
    let byID: [String: Session]

    /// The list's cards; drawn false for none under any, as the Repo view
    /// draws them.
    init(_ sessions: [Session], drawn: Bool = true) {
        let byID = Dictionary(sessions.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        var under: [String: [Session]] = [:], leads: [String: [String]] = [:]
        if drawn {
            for s in sessions {
                var chain: [String] = []
                var at = s.lead
                var ring = false
                while let l = at, !l.isEmpty, let ls = byID[l] {
                    if l == s.id || chain.contains(l) || chain.count == Self.maxDepth {
                        ring = true
                        break
                    }
                    chain.insert(l, at: 0)
                    at = ls.lead
                }
                guard !ring, let direct = chain.last else { continue }
                leads[s.id] = chain
                under[direct, default: []].append(s)
            }
        }
        self.under = under
        self.leads = leads
        self.byID = byID
    }

    /// The cards in the order drawn: each that is under none, then those
    /// under it, each with those under it in turn.
    func drawn(_ sessions: [Session]) -> [Session] {
        var out: [Session] = []
        for s in sessions where leads[s.id] == nil { walk(s, into: &out) }
        return out
    }

    /// s, then those under it, each with those under it in turn.
    func walk(_ s: Session, into out: inout [Session]) {
        out.append(s)
        for c in under[s.id] ?? [] { walk(c, into: &out) }
    }

    /// The sidebar's id of the cards under lead id, which a drop aiming
    /// under it lights (DropModel.Landing.lit).
    static func litID(_ id: String) -> String { "lead:" + id }
}

extension Session {
    /// The session it is under, nil for none.
    var leadKey: String? { lead.flatMap { $0.isEmpty ? nil : $0 } }
}

extension Store {
    /// The leads above session id, the nearest first, as many as the core
    /// keeps.
    func leadChain(_ id: String) -> [String] {
        var out: [String] = []
        var at = sessions.first { $0.id == id }?.leadKey
        while let l = at, l != id, !out.contains(l), out.count < Crew.maxDepth {
            out.append(l)
            at = sessions.first { $0.id == l }?.leadKey
        }
        return out
    }

    /// Whether s, put just before session before, or last, comes out from
    /// under its lead, as the core's reorder takes it out: anywhere but
    /// among those under its lead.
    func comesOut(_ s: Session, before: String?) -> Bool {
        guard let l = s.leadKey else { return false }
        guard let before else { return true }
        let chain = leadChain(before)
        return !chain.contains(l) || chain.contains(s.id)
    }

    /// How many leads deep the cards under id go below it: 0 for none.
    func crewHeight(_ id: String) -> Int {
        var h = 0
        for s in sessions where s.leadKey != nil {
            if let k = leadChain(s.id).firstIndex(of: id) { h = max(h, k + 1) }
        }
        return h
    }

    /// The cards that list may go under, in the list's order: this Mac's,
    /// in their space, none of them nor of those under them, and none that
    /// would take one of them more than Crew.maxDepth leads deep.
    func leadChoices(for list: [Session]) -> [Session] {
        let ids = Set(list.map(\.id))
        let spaces = Set(list.map(\.spaceKey))
        let height = list.map { crewHeight($0.id) }.max() ?? 0
        return sessions.filter { s in
            s.peerName == nil && !ids.contains(s.id) && spaces == [s.spaceKey]
                && leadChain(s.id).allSatisfy { !ids.contains($0) }
                && leadChain(s.id).count + 1 + height <= Crew.maxDepth
        }
    }

    /// Puts list under session lead, each in its place, its group and
    /// Pinned or Parked with it, with the cards under it: just before
    /// session before of those under it, or just after after, else last.
    /// They show there at once; should the core refuse, they go back.
    func putUnder(_ list: [Session], lead: String, before: String? = nil, after: String? = nil) {
        guard canLead, let l = sessions.first(where: { $0.id == lead }) else { return }
        // One under another of list goes with it, as the core does.
        let all = Set(list.map(\.id))
        let ids = list.map(\.id).filter { $0 != lead && !leadChain($0).contains(where: all.contains) }
        guard !ids.isEmpty else { return }
        let was = sessions
        preview { rows in
            let set = Set(ids)
            var moved = rows.filter { set.contains($0.id) }
            rows.removeAll { set.contains($0.id) }
            for i in moved.indices {
                moved[i].lead = lead
                moved[i].pinned = l.pinned
                moved[i].parked = l.parked
                moved[i].group = l.group
                moved[i].space = l.space
            }
            // Just before before, else after after's cards, else after the
            // lead's.
            let crew = Crew(rows)
            func end(_ id: String) -> Int? {
                guard let s = crew.byID[id], let i = rows.firstIndex(where: { $0.id == id }) else { return nil }
                var block: [Session] = []
                crew.walk(s, into: &block)
                let ids = Set(block.map(\.id))
                return (rows.lastIndex { ids.contains($0.id) } ?? i) + 1
            }
            var at = rows.count
            if let b = before, let i = rows.firstIndex(where: { $0.id == b }) {
                at = i
            } else if let a = after, let e = end(a) {
                at = e
            } else if let e = end(lead) {
                at = e
            }
            rows.insert(contentsOf: moved, at: min(at, rows.count))
            for j in rows.indices { rows[j].order = j }
        }
        let one = list.count == 1 ? "“\(list[0].name)”" : "\(list.count) sessions"
        leadCall(LeadArgs(sessions: ids, lead: lead, before: before, after: after), was: was,
                 failed: "put \(one) under “\(l.name)”")
    }

    /// Takes list out from under their leads: each stays in its lead's
    /// place, just after the lead and the cards under it.
    func takeOut(_ list: [Session]) {
        let ids = list.filter { $0.leadKey != nil }.map(\.id)
        guard canLead, !ids.isEmpty else { return }
        let was = sessions
        preview { rows in
            for i in rows.indices where ids.contains(rows[i].id) { rows[i].lead = nil }
        }
        let one = list.count == 1 ? "“\(list[0].name)”" : "\(list.count) sessions"
        leadCall(LeadArgs(sessions: ids), was: was, failed: "take \(one) out")
    }

    /// Asks the core for the lead op; should it refuse, the rows go back as
    /// they were.
    private func leadCall(_ a: LeadArgs, was: [Session], failed what: String) {
        Task {
            do {
                _ = try await client.call("lead", a, as: LeadResult.self)
            } catch {
                preview { rows in
                    for i in rows.indices {
                        guard let old = was.first(where: { $0.id == rows[i].id }) else { continue }
                        rows[i].order = old.order
                        rows[i].lead = old.lead
                        rows[i].pinned = old.pinned
                        rows[i].parked = old.parked
                        rows[i].group = old.group
                        rows[i].space = old.space
                    }
                }
                say("Couldn’t \(what): \(error.localizedDescription)", error: true)
            }
        }
    }

    /// What the core does with a move, shown ahead of its frames: the
    /// cards under a card whose place changed go with it, and a card whose
    /// place changed without its lead comes out from under it. was is the
    /// rows before the change, sessions the rows after it.
    static func carryCrews(_ sessions: inout [Session], from was: [Session]) {
        let before = Dictionary(was.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        struct Place: Equatable {
            let pinned, parked: Bool
            let group, space: String
        }
        func place(_ s: Session) -> Place { Place(pinned: s.isPinned, parked: s.isParked, group: s.groupKey ?? "", space: s.spaceKey) }
        // A pass a level: the cards under those under a lead follow after.
        for _ in 0 ..< Crew.maxDepth {
            var changed = false
            let index = Dictionary(sessions.enumerated().map { ($1.id, $0) }, uniquingKeysWith: { a, _ in a })
            for i in sessions.indices {
                let s = sessions[i]
                guard let l = s.leadKey, let li = index[l], let old = before[s.id], old.leadKey == l,
                      let oldLead = before[l] else { continue }
                let lead = sessions[li]
                let moved = place(s) != place(old), leadMoved = place(lead) != place(oldLead)
                if !moved, leadMoved, place(old) == place(oldLead) {
                    sessions[i].pinned = lead.pinned
                    sessions[i].parked = lead.parked
                    sessions[i].group = lead.group
                    sessions[i].space = lead.space
                    changed = true
                } else if moved, !leadMoved {
                    sessions[i].lead = nil
                    changed = true
                }
            }
            if !changed { break }
        }
    }
}

/// A card's lead items, for it or every card picked with it: Put Under,
/// with the cards it may go under, and Take Out from under its lead.
@MainActor
struct LeadMenu: View {
    @Environment(Store.self) private var store
    let list: [Session]

    var body: some View {
        if store.canLead, list.allSatisfy({ $0.peerName == nil }) {
            let n = list.count
            let choices = store.leadChoices(for: list)
            if !choices.isEmpty {
                Menu(n == 1 ? "Put Under" : "Put \(n) Under") {
                    ForEach(choices) { s in
                        Button(s.name) { store.putUnder(list, lead: s.id) }
                            .disabled(list.allSatisfy { $0.leadKey == s.id })
                    }
                }
            }
            let leads = Set(list.compactMap(\.leadKey))
            if leads.count == 1, let l = leads.first, let lead = store.sessions.first(where: { $0.id == l }) {
                Button("Take Out from Under “\(lead.name)”") { store.takeOut(list) }
            } else if !leads.isEmpty {
                Button("Take \(n) Out from Under Their Leads") { store.takeOut(list) }
            }
        }
    }
}
