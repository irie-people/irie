import AppKit
import SwiftUI

/// The sidebar: a card per session, each with its helpers under it. The List
/// view is one list; the Repo view is a tree, a group per repo. Either way
/// the cards keep the list's one order, which only the user changes, and the
/// parked ones wait in the Parked group at the end, so a state change only
/// changes a card's mark and colours, never where it is (DESIGN §4.1). A
/// click shows that agent's terminal and gives it the keyboard; the arrow
/// keys walk the cards and keep the keyboard here, and z parks or unparks
/// the selected card. The switch between the views, the selected session's
/// details and the notepad sit above the task bar, on one panel with it.
///
/// It reads none of the rows itself, only whether there are any: a frame
/// about a row redraws the list (SessionList) and the views that show that
/// row, but never this, its title bar items or the panel under the list.
@MainActor
struct SidebarView: View {
    @Environment(Store.self) private var store

    /// The least room the cards keep, however tall the details are dragged:
    /// a group's header and two cards.
    static let cardsLeast: CGFloat = 132

    var body: some View {
        // One row of its own above the cards: Irie's mark, its name and the
        // counts sit in the title bar, beside the traffic lights.
        VStack(spacing: 0) {
            // The header sits lighter than the list, with rounded bottom
            // corners and a hairline along them, like the footer.
            FindField()
                .band(Theme.card, facing: .bottom)
                .zIndex(1)
            // What keeps agents from starting, and a first task's steps
            // (Onboarding.swift).
            ReadyBanner()
            CoachCard()
            SessionList()
                .frame(minHeight: Self.cardsLeast)
            // The spaces, a chip each (Spaces.swift).
            if store.canSpaces { SpaceBar() }
            ReviewDock()
            // The footer sits lighter than the list, with rounded top
            // corners and a hairline along them: the switch between the
            // views, the details and the task bar, on one panel.
            VStack(spacing: 0) {
                if store.hasRows {
                    ModeSwitch()
                }
                // The details, once there is a session to pick: small until
                // their edge is dragged, and the cards have the rest.
                if store.hasRows || !store.outside.isEmpty {
                    DetailsPanel()
                }
                // The notes for later, between the details and the task
                // bar they go to (NotesPanel.swift).
                if store.notes.shown {
                    NotesPanel()
                }
                TaskBar()
            }
            .band(Theme.card, facing: .top)
            // It takes its height before the cards, which keep their least.
            .layoutPriority(1)
        }
        // How wide the sidebar is, and where, for the counts' room in the
        // title bar over it.
        .background { TitleBarRoom.Probe(part: .sidebar) }
        .background(Theme.sidebar.ignoresSafeArea())
        .toolbar {
            // Both over the sidebar, beside the traffic lights and above the
            // find field: macOS sets automatic items in their own column's
            // part of the bar, leading to trailing. A .navigation item goes
            // to the detail column's bar, ahead of its title, and a
            // .primaryAction one to the bar's leading edge. Short of room,
            // the bar would move its trailing item into the overflow menu,
            // so the counts draw tighter to fit the room it leaves them
            // (TitleBarRoom).
            //
            // Reversed (Store.reversed), the bar keeps its order while the
            // columns swap sides, so its part before the sidebar's edge lies
            // over the terminal: the terminal side's items go there, and
            // these over the sidebar, in the terminal side's part
            // (TerminalArea).
            if store.reversed {
                SessionBarItems.items(store: store, reversed: true)
            } else {
                ToolbarItem(placement: .automatic) { TitleName() }
                ToolbarItem(placement: .automatic) { Counts() }
            }
        }
        // The toggle would crowd them out of the title bar; View >
        // Hide Sidebar (SidebarCommands) still hides it.
        .toolbar(removing: .sidebarToggle)
        .modifier(OutsideMoveConfirmation())
    }
}

/// The cards, in their groups, then the sessions outside Irie; or what to do
/// while there are none. It draws again whenever a row changes, and each card
/// in it only when its own row does (SessionCard).
@MainActor
private struct SessionList: View {
    @Environment(Store.self) private var store
    @FocusState private var listFocused: Bool

    /// How tall the fade at the list's foot is.
    static let fade: CGFloat = 14

    var body: some View {
        let groups = store.drawnGroups
        if case let .offline(why) = store.link, store.sessions.isEmpty {
            Offline(why: why, socket: store.socketPath)
        } else if store.sessions.isEmpty && store.outside.isEmpty {
            if store.link == .connecting {
                Hint(text: "Connecting to \(Brand.name)…")
            } else {
                Welcome()
            }
        } else if groups.isEmpty && store.drawnOutside.isEmpty {
            Hint(text: "No sessions match “\(store.filter)”.")
        } else {
            // Where the selected card is drawn, which the list keeps in
            // sight: it scrolls there when the selection moves, and when the
            // card goes to another group, as a pin takes it to the top.
            let shown = store.outsideSelection == nil ? store.selection.flatMap { CardPlace.of($0, in: groups) } : nil
            ScrollViewReader { proxy in
                ScrollView {
                    // One clock for every card's age.
                    TimelineView(.periodic(from: .now, by: 30)) { ctx in
                        LazyVStack(alignment: .leading, spacing: 6) {
                            // Under Pinned, a faint line marks where the List
                            // view's cards start.
                            let underPinned = groups.first?.id == SessionGroup.pinned ? groups.dropFirst().first?.id : nil
                            // Under the List view's last card, a strip takes a
                            // dropped card or group to the top of the list,
                            // last (Drops.swift).
                            let lastList = store.canGroup && store.mode == .list ? groups.last(where: { $0.bare || $0.userGroup != nil })?.id : nil
                            ForEach(groups) { g in
                                // The List view's cards of no group of yours
                                // need no header. A header after cards keeps
                                // more room above it than below, so it reads
                                // as the start of its own cards.
                                if !g.bare {
                                    GroupHeader(group: g)
                                        .padding(.top, g.id == groups.first?.id ? 0 : Theme.headGap)
                                } else if g.id == underPinned {
                                    Capsule().fill(Theme.edge).frame(height: 1)
                                        .padding(.horizontal, 6).padding(.vertical, 4)
                                        .accessibilityHidden(true)
                                }
                                if store.isOpen(g) {
                                    if let node = g.node {
                                        // Your group's cards and groups hang off
                                        // a rail, so where the group ends shows.
                                        GroupTree(node: node, group: g.id, order: g.sessions, listFocused: listFocused, now: ctx.date)
                                    } else {
                                        cards(g, now: ctx.date)
                                    }
                                }
                                if g.id == lastList {
                                    EndStrip()
                                }
                            }
                            OutsideSection(now: ctx.date, listFocused: listFocused)
                        }
                        .padding(.horizontal, ListLayout.inset)
                        .padding(.top, 3)
                        // Clear of the fade at the foot, scrolled to the end.
                        .padding(.bottom, Self.fade)
                    }
                    // A drag held near the list's top or bottom edge
                    // scrolls it (DragScroll.swift).
                    .background(alignment: .topLeading) {
                        DragScrolling().frame(width: 1, height: 1).accessibilityHidden(true)
                    }
                    // The cards fade into the sidebar's ground as they go
                    // under the footer, so one cut off there reads as more
                    // below rather than as a card under a sheet (Roots'
                    // principles §2.8).
                    .overlay(alignment: .bottom) {
                        LinearGradient(colors: [Theme.sidebar.opacity(0), Theme.sidebar], startPoint: .top, endPoint: .bottom)
                            .frame(height: Self.fade)
                            .allowsHitTesting(false)
                            .accessibilityHidden(true)
                    }
                    // What a drag holds lands anywhere in the list, and a
                    // line shows where (Drops.swift).
                    .overlayPreferenceValue(DropRowFrames.self) { DropLine(frames: $0) }
                    .onDrop(of: [.text], delegate: ListDrop(store: store))
                }
                .onChange(of: shown) { _, to in
                    guard let to else { return }
                    proxy.scrollTo(to)
                    // Cards far down the list are made as they come into
                    // sight, so the first scroll can stop short of one, as
                    // when the terminal moves to it by another hand. Once
                    // they are made, again: nothing, when it's in sight.
                    DispatchQueue.main.async {
                        if store.selection == to.session { proxy.scrollTo(to) }
                    }
                }
                .onChange(of: store.outsideSelection) {
                    if let k = store.outsideSelection { proxy.scrollTo("outside:" + k) }
                }
                // A list drawn afresh starts at its top: at launch, when the
                // core's first rows bring the shown session with them, and
                // when a palette draws the sidebar anew. The selected card
                // comes into sight then too, or its edge and the lines from
                // it to the terminal stay out of sight below the others
                // until the selection moves (TabLink.swift). After this
                // drawing, once the cards are laid out.
                .onAppear {
                    DispatchQueue.main.async {
                        if let k = store.outsideSelection {
                            proxy.scrollTo("outside:" + k)
                        } else if let id = store.selection, let to = CardPlace.of(id, in: store.drawnGroups) {
                            proxy.scrollTo(to)
                        }
                    }
                }
            }
            .focusable()
            .focusEffectDisabled()
            .focused($listFocused)
            .onChange(of: store.focusSidebar) { listFocused = true }
            // The arrows walk on into the outside rows, which they only select.
            // A name open to edit keeps its keys.
            .onKeyPress(.upArrow) {
                guard store.renaming == nil, store.renamingGroup == nil else { return .ignored }
                store.walk(-1)
                return .handled
            }
            .onKeyPress(.downArrow) {
                guard store.renaming == nil, store.renamingGroup == nil else { return .ignored }
                store.walk(1)
                return .handled
            }
            // Escape puts down the cards picked with ⌘ or ⇧ (Tabs.swift).
            .onKeyPress(.escape) {
                guard store.renaming == nil, store.renamingGroup == nil, !store.picked.isEmpty else { return .ignored }
                store.pickNone()
                return .handled
            }
            .onKeyPress(.return) {
                guard store.renaming == nil, store.renamingGroup == nil else { return .ignored }
                if let o = store.selectedOutside {
                    store.explainOutside(o)
                    return .handled
                }
                guard let id = store.selection else { return .ignored }
                store.show(id, focus: true)
                return .handled
            }
            // z parks or unparks the selected card, and Z folds Parked.
            .onKeyPress(characters: CharacterSet(charactersIn: "zZ"), phases: .down) { press in
                guard store.renaming == nil, store.renamingGroup == nil, store.canPark, press.modifiers.subtracting([.shift, .capsLock]).isEmpty else { return .ignored }
                if press.modifiers.contains(.shift) {
                    store.foldParked()
                } else if store.closable != nil {
                    store.toggleParked()
                } else {
                    return .ignored
                }
                return .handled
            }
            .accessibilityLabel("Sessions")
        }
    }

    /// A group's cards, each with its helpers, and the cards under it, if
    /// it is a lead (CrewTree). Each card is drawn again only when what it
    /// shows changed (SessionCard.==): a frame about one session redraws
    /// one card, not the list.
    @ViewBuilder private func cards(_ g: SessionGroup, now: Date) -> some View {
        let first = g.sessions.first?.id, last = g.sessions.last?.id
        let crew = Crew(g.sessions, drawn: store.mode == .list)
        ForEach(g.sessions.filter { crew.leads[$0.id] == nil }) { s in
            SessionCard(session: s, selected: s.id == store.selection && store.outsideSelection == nil,
                        picked: store.picked.contains(s.id),
                        listFocused: listFocused, now: now, first: s.id == first, last: s.id == last)
                .equatable()
                .id(CardPlace(group: g.id, session: s.id))
                .dropRow(s.id)
            // Only a session with helpers has the rows: wrapped, empty ones
            // would take the stack's spacing. They count with the card for
            // drops.
            if HelperRows.has(s) {
                HelperRows(session: s)
                    .equatable()
                    .dropRow(s.id)
            }
            if crew.under[s.id] != nil {
                CrewTree(lead: s.id, crew: crew, group: g.id, first: first, last: last, listFocused: listFocused, now: now)
            }
        }
    }
}

/// Where the list draws a card: the group it is in, the outermost for a card
/// in one of your groups, and its session. The list knows each card by both.
/// Known by its session alone, a card that went to another group while the
/// window was open, as a pin or a park takes it, kept the view the lazy list
/// had made for it in the group it left: drawn in its new place, but never
/// brought up to date, so it never showed the selection, nor the lines from
/// it to the terminal (TabLink.swift). Known by both, it is made afresh in
/// its new group.
private struct CardPlace: Hashable {
    let group: String
    let session: String

    /// Where session id's card is among groups, if any of them holds it.
    static func of(_ id: String, in groups: [SessionGroup]) -> CardPlace? {
        groups.first { g in g.sessions.contains { $0.id == id } }.map { CardPlace(group: $0.id, session: id) }
    }
}

/// What one of your groups holds, under its header: its cards and the
/// groups inside it, in the list's one order, off a rail that shows where
/// the group ends. A group inside draws its own header and rail, one step
/// further in, as a folder inside a folder.
@MainActor
private struct GroupTree: View {
    @Environment(Store.self) private var store
    let node: GroupNode
    /// The outermost group's id, which its cards' places name.
    let group: String
    /// Every card of the outermost group, which the Move keys walk.
    let order: [Session]
    let listFocused: Bool
    let now: Date

    var body: some View {
        // Its rail lights while a drop aims inside it (Drops.swift).
        let lit = store.drop?.lit == SessionGroup.userID(node.id) && store.drop?.same == false
        // A card under a lead of the group is drawn under the lead's card.
        let crew = Crew(node.items.compactMap(\.card))
        VStack(alignment: .leading, spacing: 6) {
            ForEach(node.items) { item in
                switch item {
                case let .card(s):
                    if crew.leads[s.id] == nil {
                        SessionCard(session: s, selected: s.id == store.selection && store.outsideSelection == nil,
                                    picked: store.picked.contains(s.id), listFocused: listFocused, now: now,
                                    first: s.id == order.first?.id, last: s.id == order.last?.id)
                            .equatable()
                            .id(CardPlace(group: group, session: s.id))
                            .dropRow(s.id)
                        if HelperRows.has(s) {
                            HelperRows(session: s)
                                .equatable()
                                .dropRow(s.id)
                        }
                        if crew.under[s.id] != nil {
                            CrewTree(lead: s.id, crew: crew, group: group, first: order.first?.id, last: order.last?.id,
                                     listFocused: listFocused, now: now)
                        }
                    }
                case let .group(sub):
                    let g = SessionGroup.of(sub)
                    GroupHeader(group: g)
                        .padding(.top, item.id == node.items.first?.id ? 0 : Theme.headGap / 2)
                    if store.isOpen(g) {
                        GroupTree(node: sub, group: group, order: order, listFocused: listFocused, now: now)
                    }
                }
            }
        }
        .padding(.leading, ListLayout.indent)
        // The rail hangs from its header's chevron, from the header's foot
        // down past the group's last card, so the header and what it holds
        // read as one.
        .overlay(alignment: .leading) {
            Capsule().fill(lit ? Theme.accent : Theme.muted.opacity(0.3)).frame(width: 2)
                .padding(.leading, ListLayout.rail - 1).padding(.top, -6).padding(.bottom, 3)
                .accessibilityHidden(true)
        }
        // Faded while its header drags it.
        .opacity(store.draggingGroup == node.id ? 0.45 : 1)
    }
}

/// The cards under a lead's card (Leads.swift): each with its helpers and
/// the cards under it in turn, a step in, off a rail in the lead's colour
/// that hangs from its card, as a group's cards hang from its header, so
/// they read as the lead's, as its helpers do.
@MainActor
private struct CrewTree: View {
    @Environment(Store.self) private var store
    let lead: String
    let crew: Crew
    /// The group its cards' places name (CardPlace).
    let group: String
    /// The first and last cards of the list it is in, which the Move keys
    /// walk.
    let first: String?
    let last: String?
    let listFocused: Bool
    let now: Date

    var body: some View {
        // Its rail lights while a drop aims under its lead (Drops.swift).
        let lit = store.drop?.lit == Crew.litID(lead) && store.drop?.same == false
        let ink = crew.byID[lead].flatMap { Look.agentInk($0) }
        VStack(alignment: .leading, spacing: 6) {
            ForEach(crew.under[lead] ?? []) { s in
                SessionCard(session: s, selected: s.id == store.selection && store.outsideSelection == nil,
                            picked: store.picked.contains(s.id), listFocused: listFocused, now: now,
                            first: s.id == first, last: s.id == last)
                    .equatable()
                    .id(CardPlace(group: group, session: s.id))
                    .dropRow(s.id)
                if HelperRows.has(s) {
                    HelperRows(session: s)
                        .equatable()
                        .dropRow(s.id)
                }
                if crew.under[s.id] != nil {
                    CrewTree(lead: s.id, crew: crew, group: group, first: first, last: last, listFocused: listFocused, now: now)
                }
            }
        }
        .padding(.leading, ListLayout.indent)
        // The rail hangs from the lead's card down past the last card
        // under it.
        .overlay(alignment: .leading) {
            Capsule().fill(lit ? Theme.accent : (ink ?? Theme.muted).opacity(ink == nil ? 0.3 : 0.55)).frame(width: 2)
                .padding(.leading, ListLayout.rail - 1).padding(.top, -6).padding(.bottom, 3)
                .accessibilityHidden(true)
        }
    }
}

/// The strip under the List view's last card: a card or a group dropped on
/// it goes to the top of the list, last, or, moved to the right, last in
/// the groups that end there (Drops.swift).
@MainActor
private struct EndStrip: View {
    var body: some View {
        Color.clear
            .frame(height: 10)
            .dropRow(DropModel.end)
            .accessibilityHidden(true)
    }
}

/// Zen's bubble (Zen.swift): the shown session's own card, as the list draws
/// it, lifted over the top-left corner of its terminal as a header, on a
/// shadow, since it lies over the work. Its buttons and menu are the card's.
/// The lines never join it to the frame it lies in (TabLink.swift), and the
/// folded list's own copy makes no join either.
@MainActor
struct ZenBubble: View {
    @Environment(Store.self) private var store
    /// Wide enough for the card's two lines, narrow enough to cover little.
    static let width: CGFloat = 280

    var body: some View {
        if let s = store.selectedRow, store.outsideSelection == nil {
            TimelineView(.periodic(from: .now, by: 30)) { ctx in
                SessionCard(session: s, selected: true, picked: false, listFocused: false, now: ctx.date,
                            first: true, last: true, inZen: true)
                    .equatable()
            }
            .frame(width: Self.width)
            .shadow(color: .black.opacity(0.3), radius: 10, y: 4)
        }
    }
}

/// One session, always two lines: its name, then what it needs from you (in
/// red), what it is doing, or how it ended, in plain words. The trailing
/// slot has a fixed width, so the name never re-wraps when the age ticks or
/// the pointer brings up the actions. The card is soft and rounded, and lies
/// flat in the list, with no edge or shadow, like a window's other tabs:
/// washed in its agent's colour while it works, tinted and edged in red
/// while it needs you. Once its own turn is over while its helpers or
/// teammates still work, it waits on them: its mark is a ring round a dot,
/// and its mark, its words and its helpers keep its colour, without the
/// wash, since it is not at work itself. The selected card stands up from
/// the others, on a gentle shadow, filled with the selection and edged in
/// its session's colour, which two lines carry on to the terminal's frame
/// (TabLink.swift).
/// A selected working card is a gradient, from the selection by its mark to
/// the colour round its terminal at the trailing end.
///
/// A card is drawn again only when what it shows changed (==): its row, its
/// selection, where the keyboard is, its place at a group's ends, or its age
/// as the label reads it. The list builds every card whenever the rows
/// change, and drawing all of them, each with its AppKit buttons and menu,
/// held the main thread for 300–570 ms at a time with 30 sessions.
@MainActor
private struct SessionCard: View, Equatable {
    @Environment(Store.self) private var store
    let session: Session
    let selected: Bool
    /// One of several cards picked with ⌘ or ⇧ (Tabs.swift).
    let picked: Bool
    let listFocused: Bool
    let now: Date
    /// First or last in its group: it can't move up, or down.
    let first: Bool
    let last: Bool
    /// Zen's copy of the card over the terminal (ZenBubble), which neither
    /// drags nor opens its name on a double click: its list is out of
    /// sight, and Rename in its menu brings the list back first.
    var inZen = false
    @State private var hovering = false
    /// The × on the card under the pointer (Settings › Tabs).
    @AppStorage(CloseFromPointer.defaultsKey) private var closeFromPointer = true
    /// The pointer's buttons and menu, made while the pointer is on the
    /// card, and kept while the … menu it opened is open (hideActions()).
    @State private var actionsShown = false

    /// The trailing slot's width: the age and tokens, or the actions.
    private static let slot: CGFloat = 66

    nonisolated static func == (a: SessionCard, b: SessionCard) -> Bool {
        a.session == b.session && a.selected == b.selected && a.picked == b.picked && a.listFocused == b.listFocused &&
            a.first == b.first && a.last == b.last &&
            Age.short(a.session.created, now: a.now) == Age.short(b.session.created, now: b.now) &&
            a.session.trod.map { TrodPrint.bright($0, now: a.now) } == b.session.trod.map { TrodPrint.bright($0, now: b.now) }
    }

    private var look: Look { Look(session) }
    /// Whether the × stands in for the mark.
    private var closeShown: Bool { hovering && closeFromPointer && !renaming }
    /// Its name drawn muted: idle and the like, and a parked finished turn,
    /// which is out of the way.
    private var quiet: Bool { look.quiet || look == .done && session.isParked }
    private var renaming: Bool { store.renaming == session.id }
    /// Its own colour while it works, so a glance tells the agents apart.
    private var tint: Color? { Look.agentTint(session) }

    var body: some View {
        HStack(alignment: .top, spacing: 8) {
            // Under the pointer, the mark gives way to a ×, as a browser's
            // tab shows one (Tabs.swift).
            ZStack {
                StateMark(look: look, tint: tint).opacity(closeShown ? 0 : 1)
                if closeShown { CloseMark(session: session) }
            }
            .padding(.top, 2)
            VStack(alignment: .leading, spacing: 2) {
                if renaming {
                    RenameField(session: session)
                } else {
                    HStack(spacing: 4) {
                        Text(session.name)
                            .font(Theme.font(13.5, quiet ? .medium : .semibold))
                            .foregroundStyle(quiet ? Theme.muted : Theme.ink)
                            .lineLimit(1)
                            .truncationMode(.tail)
                        if let t = session.trod { TrodPrint(trod: t, now: now) }
                    }
                }
                Text(status)
                    .font(Theme.font(12, look.loud ? .semibold : .regular))
                    .foregroundStyle(statusInk)
                    .lineLimit(1)
                    .truncationMode(.tail)
                // How often it woke cold today and what that cost, once it
                // matters: the core sends the words only then (DESIGN §6.3).
                // Two lines, so a narrow card keeps the price.
                if let words = session.rebuilds?.words {
                    Text(words)
                        .font(Theme.font(11))
                        .foregroundStyle(deep == nil ? Theme.muted : Theme.ink)
                        .lineLimit(2)
                        .truncationMode(.tail)
                        .fixedSize(horizontal: false, vertical: true)
                }
                // A known advisory for its harness or a package its lock
                // names, and the version that fixes it (DESIGN §4.21), in
                // the meter's quiet words. Three lines, so a narrow card
                // keeps the version to update to.
                if let words = session.lock?.words {
                    Text(words)
                        .font(Theme.font(11))
                        .foregroundStyle(deep == nil ? Theme.muted : Theme.ink)
                        .lineLimit(3)
                        .truncationMode(.tail)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            ZStack(alignment: .topTrailing) {
                VStack(alignment: .trailing, spacing: 2) {
                    Text(Age.short(session.created, now: now))
                    Text(session.tokens.map { Tokens.short($0.total) } ?? " ")
                }
                .font(Theme.font(11)).monospacedDigit()
                // In ink over a selected working card's deep end.
                .foregroundStyle(deep == nil ? Theme.muted : Theme.ink)
                .opacity(hovering ? 0 : 1)
                // Only the card under the pointer has them: 30 hidden sets
                // of AppKit buttons and menus cost every drawing. A boosted
                // card has its boost button alone, which stays.
                if actionsShown || session.isPromoted {
                    QuickActions(session: session, ink: deep != nil, first: first, last: last,
                                 all: actionsShown, hovering: hovering)
                }
            }
            .frame(width: Self.slot, alignment: .trailing)
        }
        .padding(.vertical, 8)
        .padding(.horizontal, Theme.inset)
        .background(ground.shadow(color: selected ? Theme.shadow : .clear, radius: 3, y: 1.5))
        .overlay(shape.strokeBorder(edge, lineWidth: edgeWidth))
        // Where the lines to the terminal start (TabLink.swift).
        .background {
            if selected {
                TabLinkCard(session: session.id, color: edge, width: edgeWidth, ground: trailingGround)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
        }
        .contentShape(shape)
        .onHover { inside in
            hovering = inside
            if inside {
                actionsShown = true
                store.hovered = session.id
            } else {
                hideActions()
                if store.hovered == session.id { store.hovered = nil }
            }
        }
        // ⌘ picks the card as well, or puts it back, and ⇧ picks the cards
        // between; a plain click shows it alone (Tabs.swift).
        .onTapGesture {
            guard !renaming else { return }
            let mods = NSEvent.modifierFlags
            if mods.contains(.command) || mods.contains(.shift) {
                store.pick(session, range: mods.contains(.shift))
            } else {
                store.pickNone()
                store.show(session.id, focus: true)
            }
        }
        // A double click opens the name to edit; its first click showed it.
        .simultaneousGesture(TapGesture(count: 2).onEnded { if !inZen { store.beginRename(session.id) } })
        .modifier(Reorderable(session: session, movable: !inZen))
        .contextMenu { Actions(session: session, first: first, last: last) }
        .help([session.name, session.detail, session.command].compactMap { $0 }.joined(separator: "\n"))
        // While the name is open to edit, VoiceOver reaches the field.
        .accessibilityElement(children: renaming ? AccessibilityChildBehavior.contain : .ignore)
        .accessibilityLabel(spoken)
        .accessibilityAddTraits(selected ? [.isButton, .isSelected] : .isButton)
        .accessibilityAction { store.show(session.id, focus: true) }
        .accessibilityActions {
            Button(session.isFrozen ? "Resume" : "Pause") { store.setFrozen(session, !session.isFrozen) }
            Button(session.isPromoted ? "Stop boosting" : "Boost") { store.setPromoted(session, !session.isPromoted) }
            if store.canPark { Button(session.isParked ? "Unpark" : "Park") { store.setParked(session, !session.isParked) } }
            if !first { Button("Move up") { store.move(session, by: -1) } }
            if !last { Button("Move down") { store.move(session, by: 1) } }
            Button("Rename") { store.beginRename(session.id) }
            if let cwd = session.cwd {
                Button("Show the folder in Finder") { store.reveal(cwd) }
                Button("Copy the folder path") { store.copy(cwd, what: "folder path") }
            }
            Button("Open in Ghostty") {
                store.show(session.id)
                store.popOut()
            }
            Button("Fork") { store.beginFork(session) }
            if let branch = session.branch, !branch.isEmpty {
                Button("Copy the branch name") { store.copy(branch, what: "branch name") }
            }
            Button("Copy the session ID") { store.copy(session.id, what: "session ID") }
            Button("Close the session") { store.close(session) }
        }
    }

    /// Drops the card's buttons and menu once the pointer has left it, but
    /// not while the … menu they opened is open: an open menu tracks in its
    /// own run loop mode, and taking its button away would close it under
    /// the pointer. They go once the menu closes, if the pointer is not back.
    private func hideActions() {
        guard RunLoop.current.currentMode == .eventTracking else {
            actionsShown = false
            return
        }
        let card = self
        RunLoop.main.perform(inModes: [.default]) {
            MainActor.assumeIsolated {
                if !card.hovering { card.actionsShown = false }
            }
        }
    }

    /// The second line. A finished jot whose work has not landed, or that
    /// waits on work of its own in the background, says so (DESIGN §4.8),
    /// as one whose helpers or teammates still work says it waits on them.
    private var status: String {
        switch look {
        case .starting: return "Starting…"
        case .frozen where session.freezing == true: return "Freezing…"
        case .done, .idle, .waiting, .resting: return detail.flatMap { $0.isEmpty ? nil : $0 } ?? Look.label(session)
        case .frozen, .paused, .pausing: return look.label
        default: return detail ?? look.label
        }
    }

    /// Its detail as the card says it. The core starts a paired machine's
    /// detail with where it runs, "on Asahi · ", which a card under that
    /// machine's own header leaves out; a parked one, among this Mac's,
    /// keeps it, and so does one whose machine isn't answering.
    private var detail: String? {
        guard let d = session.detail, let h = session.peerName, !session.isParked else { return session.detail }
        let lead = "on \(h) · "
        return d.hasPrefix(lead) ? String(d.dropFirst(lead.count)) : d
    }

    /// Red while it needs you; what a jot left in the accent; what it waits
    /// on in its agent's colour, the colour of the helpers under it.
    private var statusInk: Color {
        if look.loud { return Theme.needs }
        if session.loose != nil { return Theme.accentInk }
        if look == .waiting { return Look.agentInk(session) ?? Theme.ink }
        return Theme.muted
    }

    private var shape: RoundedRectangle { RoundedRectangle(cornerRadius: Theme.radius, style: .continuous) }

    /// The fill, its wash, and a selected working card's deep end across the
    /// trailing slot.
    private var ground: some View {
        shape.fill(fill)
            .overlay { if let wash { shape.fill(wash) } }
            .overlay(alignment: .trailing) {
                if let deep {
                    LinearGradient(colors: [deep.opacity(0), deep], startPoint: .leading, endPoint: .trailing)
                        .frame(width: Self.slot + Theme.inset)
                }
            }
            .clipShape(shape)
    }

    /// The selection's fill is full even while the terminal has the keyboard,
    /// so the shown session is plain to see; the edge tells where the
    /// keyboard is.
    private var fill: Color {
        if selected || picked { return Theme.selection }
        if look.loud { return Theme.needsTint }
        return hovering ? Theme.hover : Theme.card
    }

    /// Its own colour across the card while it works, fullest by the mark and
    /// fading into the fill toward the trailing slot. A selected card turns
    /// it round: the selection by the mark, turning to its own colour, which
    /// deepens across the trailing slot into the colour round its terminal.
    private var wash: LinearGradient? {
        guard let c = Look.agentWash(session) else { return nil }
        let colors = selected ? [c.opacity(0), c] : [c, c.opacity(0.5)]
        return LinearGradient(colors: colors, startPoint: .leading, endPoint: .trailing)
    }

    private var deep: Color? { selected ? Look.agentDeep(session) : nil }

    /// A selected card's ground at its trailing edge, bottom first: the fill,
    /// then the full ends of its wash and of its deep end. The lines from it
    /// paint these over its edge where they open it (TabLink.swift).
    private var trailingGround: [Color] { [fill] + [Look.agentWash(session), deep].compactMap { $0 } }

    /// Round the selected card, the colour of the terminal's frame and the
    /// lines between them; a faint accent round the one under the pointer;
    /// red round one that needs you. The rest have none: a working card's
    /// agent shows in its mark and its wash.
    private var edge: Color {
        if selected { return Look.edge(session) }
        if picked { return Theme.accent.opacity(0.8) }
        if hovering { return Theme.accent.opacity(0.45) }
        return look.loud ? Theme.needs.opacity(0.5) : .clear
    }

    /// The selected card's edge is as wide as the lines from it, and bolder
    /// while the list has the keyboard, so its colour always matches the
    /// lines' and the frame's while its width tells where the keyboard is.
    /// The lines narrow from it as they curve away.
    private var edgeWidth: CGFloat { selected ? (listFocused ? 2.5 : TabLink.width) : picked ? 1.5 : 1 }

    private var spoken: String {
        var parts = [session.name, Look.label(session)]
        if session.isPromoted { parts.append("boosted") }
        if let d = session.detail, !d.isEmpty { parts.append(d) }
        parts.append("started " + Age.spoken(session.created, now: now))
        if let t = session.tokens { parts.append("\(t.total) tokens") }
        return parts.joined(separator: ", ")
    }
}

/// A session's name, open to edit in its card at the name's size, so the
/// card keeps its height. Return renames the session, Esc keeps the name,
/// and clicking elsewhere renames it, as in Finder. What is typed lives in
/// the store, which renames it when another session is shown.
@MainActor
private struct RenameField: View {
    @Environment(Store.self) private var store
    let session: Session
    @FocusState private var focused: Bool

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: 4, style: .continuous)
        // A frame like the find field's, just outside the text, so the name
        // stays where it was drawn.
        TextField("Name", text: Bindable(store).renameText)
            .textFieldStyle(.plain)
            .font(Theme.font(13.5, .semibold))
            .foregroundStyle(Theme.ink)
            .focused($focused)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 3)
            .background(shape.fill(Theme.field))
            .overlay(shape.strokeBorder(Theme.sunEdge, lineWidth: 1))
            .padding(.horizontal, -3)
            // After the card has drawn it, so the field can take the keyboard.
            .task { focused = true }
            .onSubmit {
                store.endRename(commit: true)
                store.focusSidebar += 1
            }
            .onExitCommand {
                store.endRename(commit: false)
                store.focusSidebar += 1
            }
            .onChange(of: focused) {
                if !focused { store.endRename(commit: true) }
            }
            .accessibilityLabel("New name for \(session.name)")
    }
}

/// A group's header: its name and count, and a chevron that folds it. A
/// folded group says how many of its sessions need you, in red, and the
/// Parked header turns red while any parked session needs you. Your group's
/// header wears a folder, renames it in place, on a double click or Rename
/// Group…, and drags its group, as a chip with its name and count; a card
/// or group dropped on it goes inside the group, and it lights while one
/// aims there (Drops.swift). Its count takes in the groups inside it.
@MainActor
private struct GroupHeader: View {
    @Environment(Store.self) private var store
    let group: SessionGroup
    @State private var hovering = false

    var body: some View {
        let open = store.isOpen(group)
        let needs = group.sessions.filter { Look($0).loud }.count
        let note = !open && needs > 0 ? "\(needs) \(needs == 1 ? "needs" : "need") you" : nil
        let lit = store.drop?.lit == group.id && store.drop?.same == false
        if let id = group.userGroup, store.renamingGroup == id {
            HStack(spacing: 5) {
                chevron(open)
                folder(open)
                GroupNameField(id: id, name: group.title)
                Spacer(minLength: 4)
                count
            }
            .padding(.horizontal, 4)
            .padding(.vertical, 2)
        } else {
            Button { store.fold(group) } label: {
                // Quieter than the cards under it: muted, and ink only under
                // the pointer, as Roots' group head is; red only while a
                // parked session needs you.
                HStack(spacing: 5) {
                    chevron(open)
                    if group.userGroup != nil { folder(open) }
                    Text(group.title)
                        .font(Theme.font(Theme.headSize, .heavy))
                        .tracking(Theme.headTracking)
                        .foregroundStyle(group.id == SessionGroup.parked && needs > 0 ? Theme.needs : hovering ? Theme.ink : Theme.muted)
                        .lineLimit(1)
                    if let note {
                        Text("· " + note).font(Theme.font(Theme.headSize, .bold)).foregroundStyle(Theme.needs).lineLimit(1)
                    }
                    Spacer(minLength: 4)
                    count
                }
                // The chevron's middle is at ListLayout.rail, over the
                // group's rail (GroupTree).
                .padding(.horizontal, 4)
                .padding(.vertical, 2)
                .background(RoundedRectangle(cornerRadius: 6, style: .continuous).fill(lit || hovering ? Theme.hover : .clear))
                .overlay(RoundedRectangle(cornerRadius: 6, style: .continuous).strokeBorder(lit ? Theme.accent : .clear, lineWidth: 1))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .onHover { hovering = $0 }
            .help(help)
            .contextMenu { GroupActions(group: group) }
            .modifier(HeaderDrag(store: store, group: group))
            // Where it is, for drops; faded while it drags its group.
            .dropRow(group.id)
            .opacity(store.draggingGroup != nil && store.draggingGroup == group.userGroup ? 0.45 : 1)
            .simultaneousGesture(TapGesture(count: 2).onEnded {
                if let id = group.userGroup { store.renamingGroup = id }
            })
            .accessibilityElement(children: .ignore)
            .accessibilityLabel([group.title, "\(group.sessions.count) sessions", note].compactMap { $0 }.joined(separator: ", "))
            .accessibilityHint(open ? "Folds the group" : "Opens the group")
            .accessibilityAddTraits([.isHeader, .isButton])
            .accessibilityAction { store.fold(group) }
            .accessibilityActions {
                if let id = group.userGroup {
                    Button("Rename group") { store.renamingGroup = id }
                    Button("Put in a new group") { store.wrapGroup(id) }
                    if store.parentGroup(id) != nil {
                        Button("Move out of \(store.groupName(store.parentGroup(id) ?? ""))") { store.moveOut(id) }
                    }
                    if store.canSpaces {
                        ForEach(Array(store.spaces.enumerated()), id: \.element.id) { i, s in
                            let key = store.spaceKey(at: i)
                            if key != store.space {
                                Button("Move to the space \(s.name)") { store.sendGroupToSpace(id, key) }
                            }
                        }
                        Button("Move to a new space") { store.newSpace(forGroup: id) }
                    }
                    Button("Ungroup") { store.ungroup(id) }
                }
            }
        }
    }

    private func chevron(_ open: Bool) -> some View {
        Image(systemName: "chevron.right")
            .font(.system(size: 8.5, weight: .heavy))
            .rotationEffect(.degrees(open ? 90 : 0))
            .foregroundStyle(Theme.muted)
            .frame(width: 10)
    }

    /// Your group's folder, open while the group is.
    private func folder(_ open: Bool) -> some View {
        Image(systemName: open ? "folder" : "folder.fill")
            .font(.system(size: 10, weight: .semibold))
            .foregroundStyle(Theme.muted)
            .accessibilityHidden(true)
    }

    private var count: some View {
        Text("\(group.sessions.count)").font(Theme.font(Theme.headSize, .bold)).monospacedDigit().foregroundStyle(Theme.muted)
    }

    private var help: String {
        if group.id == SessionGroup.pinned {
            return "Kept at hand, at the top. No close but yours of one alone reaches them: not Close Others, Close Below, Close All Finished nor close when done, but for a card pinned only with the card it is under, which still closes when its work is through. Drag one out, or Unpin it, to put it back."
        }
        if group.id == SessionGroup.parked {
            return "Out of the way, and still running. Unpark one with its P button, z, or a drag out of Parked; ⌘Z takes back the last park."
        }
        if let h = group.host {
            return "\(Brand.name)’s sessions on \(h), the machine paired with this Mac. They run there, in the order they have there."
        }
        if let id = group.userGroup {
            let path = store.groupTitle(id)
            let name = path.contains("›") ? path : "\(group.title), a group of yours"
            return "\(name). Drag the header to move the group, into another group or out of one, or onto a space under the list, or its + for a new space; drop a card or a group on it to put it inside, or on its top edge just before it; double-click to rename it; right-click to move it, ungroup it or close its sessions."
        }
        return group.path.map(Age.tilde) ?? group.title
    }
}

/// Lets your group's header be dragged, the group with it, as a chip with
/// its name and count (Drops.swift).
@MainActor
private struct HeaderDrag: ViewModifier {
    let store: Store
    let group: SessionGroup

    func body(content: Content) -> some View {
        if let id = group.userGroup {
            content.onDrag {
                store.beginDrag(group: id)
            } preview: {
                GroupChip(name: group.title, count: group.sessions.count)
            }
        } else {
            content
        }
    }
}

/// A session's helpers, its running subagents, under its card: each one's
/// kind and what it is doing, in red when it needs you. Three at most, then
/// how many more.
@MainActor
private struct HelperRows: View, Equatable {
    @Environment(Store.self) private var store
    let session: Session

    nonisolated static func == (a: HelperRows, b: HelperRows) -> Bool { a.session == b.session }

    /// Whether the session has any helper or teammate to show.
    static func has(_ s: Session) -> Bool { !(s.subagents ?? []).isEmpty || !(s.team ?? []).isEmpty }

    var body: some View {
        // Those hidden from the card keep working, out of sight here
        // (Tabs.swift); a line says how many, and brings them back.
        let hidden = store.hiddenSubs[session.id] ?? []
        let helpers = (session.subagents ?? []).filter { !hidden.contains($0.agent) }
        let team = (session.team ?? []).filter { !hidden.contains("team:" + $0.session) }
        let away = (session.subagents ?? []).count - helpers.count + (session.team ?? []).count - team.count
        // In their orchestrator's colour while work goes on in it, its own
        // or theirs once its turn is over, so they read as its.
        let own = Look.agentInk(session)
        if !helpers.isEmpty || !team.isEmpty || away > 0 {
            VStack(alignment: .leading, spacing: 2) {
                ForEach(helpers.prefix(3)) { h in
                    SubRow(session: session, key: h.agent, name: h.type ?? "Helper") {
                        let loud = h.needsYou == true
                        let shown = store.helperShown && store.selection == session.id && store.openHelpers[session.id] == h.agent
                        // A click shows the helper beside its session's conversation.
                        Button { store.openHelper(h.agent, in: session.id) } label: {
                            HStack(spacing: 5) {
                                Text("↳").font(Theme.font(12)).foregroundStyle(own ?? Theme.muted)
                                Text(h.type ?? "Helper").font(Theme.font(12, .bold)).foregroundStyle(loud ? Theme.needs : own ?? Theme.ink)
                                if let d = h.detail, !d.isEmpty {
                                    Text(d).font(Theme.font(12, loud ? .semibold : .regular)).foregroundStyle(loud ? Theme.needs : own ?? Theme.muted)
                                }
                            }
                            .lineLimit(1)
                            .padding(.horizontal, 6)
                            .padding(.vertical, 1)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(RoundedRectangle(cornerRadius: 6, style: .continuous).fill(shown ? Theme.selection : .clear))
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .help([h.type, h.detail, h.command].compactMap { $0 }.joined(separator: "\n"))
                        .accessibilityHint("Shows the helper beside the conversation")
                    }
                }
                if helpers.count > 3 {
                    Text("and \(helpers.count - 3) more helpers").font(Theme.font(12)).foregroundStyle(own ?? Theme.muted)
                }
                // Its teammates, whose terminals stand beside its own.
                ForEach(team.prefix(3)) { m in
                    SubRow(session: session, key: "team:" + m.session, name: m.name) {
                        Button { store.showTeam(session.id) } label: {
                            HStack(spacing: 5) {
                                Text("⊞").font(Theme.font(12)).foregroundStyle(own ?? Theme.muted)
                                Text(m.name).font(Theme.font(12, .bold)).foregroundStyle(own ?? Theme.ink)
                                Text(m.dead == true ? (m.exitCode ?? 0) == 0 ? "Done" : "Failed" : m.working == true ? m.title ?? "Working" : "Waiting")
                                    .font(Theme.font(12)).foregroundStyle(own ?? Theme.muted)
                            }
                            .lineLimit(1)
                            .padding(.horizontal, 6)
                            .padding(.vertical, 1)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .help([m.name, m.type, m.title].compactMap { $0 }.joined(separator: "\n"))
                        .accessibilityHint("Shows the session's terminal beside its teammates'")
                    }
                }
                if team.count > 3 {
                    Text("and \(team.count - 3) more teammates").font(Theme.font(12)).foregroundStyle(own ?? Theme.muted)
                }
                if away > 0 {
                    Button { store.showSubs(session.id) } label: {
                        Text("\(away) hidden · Show").font(Theme.font(12)).foregroundStyle(own ?? Theme.muted)
                    }
                    .buttonStyle(.plain)
                    .help("Show the helpers and teammates hidden from this card")
                }
            }
            // Under the card's name: its inset, its mark and the gap, less
            // each line's own inset.
            .padding(.leading, 28)
            .padding(.trailing, Theme.inset)
            .frame(maxWidth: .infinity, alignment: .leading)
            // Tucked under its card, nearer it than the next card is, so the
            // card and its helpers read as one (Roots' principles §2.6).
            .padding(.top, -4)
            .accessibilityElement(children: .contain)
        }
    }
}

/// The switch between the List and Repo views, above the details.
@MainActor
private struct ModeSwitch: View {
    @Environment(Store.self) private var store

    var body: some View {
        HStack(spacing: 2) {
            ForEach(SidebarMode.allCases, id: \.self) { m in
                let on = store.mode == m
                Button { store.choose(m) } label: {
                    Text(m.title)
                        .font(Theme.font(12, .bold))
                        .foregroundStyle(on ? Theme.ink : Theme.muted)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 3)
                        .background(RoundedRectangle(cornerRadius: 8, style: .continuous).fill(on ? Theme.card : Color.clear)
                            .shadow(color: on ? Theme.shadow : Color.clear, radius: 1.5, y: 0.5))
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .help(m == .list ? "One list, in your order: only you move a card" : "Group the sessions by repo, with their helpers")
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
        .padding(2)
        .background(RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.panel))
        .overlay(RoundedRectangle(cornerRadius: 10, style: .continuous).strokeBorder(Theme.edge, lineWidth: 1))
        .frame(maxWidth: 190)
        // As far from the footer's top as the task bar is from its foot.
        .padding(.top, 10)
        .accessibilityElement(children: .contain)
        .accessibilityLabel("Group the sessions")
    }
}

/// What a hovered card offers. They sit in the card's fixed trailing slot,
/// three icons 16 points wide and the menu 18, so the name keeps its room;
/// VoiceOver gets them, and more, as the card's actions. A boosted card
/// keeps its boost button, filled, where it is once the pointer leaves:
/// the one mark that it is boosted, beside its age, and a click on it puts
/// the card back among the rest. The others leave their room empty then, so
/// it never moves, and their buttons and menu cost nothing.
@MainActor
private struct QuickActions: View {
    @Environment(Store.self) private var store
    let session: Session
    /// All in ink, over a selected working card's deep end.
    let ink: Bool
    /// First or last in its group (SessionCard).
    let first: Bool
    let last: Bool
    /// Whether the card has made all of them (SessionCard's actionsShown),
    /// or only a boosted card's boost button.
    let all: Bool
    /// Whether the pointer is on the card: the rest show only then.
    let hovering: Bool

    var body: some View {
        let promote = hovering || session.isPromoted
        HStack(spacing: 0) {
            // A click on the card types to it; the folder is in the menu.
            other(16) { PauseButton(session: session) }
            PromoteButton(session: session, ink: ink).modifier(Shown(on: promote))
            if store.canPark { other(16) { ParkButton(session: session, onCard: true) } }
            other(18) {
                Menu {
                    Actions(session: session, first: first, last: last)
                } label: {
                    Image(systemName: "ellipsis")
                }
                .menuStyle(.borderlessButton)
                .menuIndicator(.hidden)
                .frame(width: 18)
                .help("More")
            }
        }
        .buttonStyle(.borderless)
        .font(.system(size: 11, weight: .semibold))
        .foregroundStyle(ink ? Theme.ink : Theme.muted)
        .accessibilityHidden(true)
    }

    /// One of the others, `width` points wide, seen only under the pointer;
    /// before the card has made them, its empty room.
    @ViewBuilder private func other<V: View>(_ width: CGFloat, @ViewBuilder _ button: () -> V) -> some View {
        if all {
            button().modifier(Shown(on: hovering))
        } else {
            Color.clear.frame(width: width, height: 18)
        }
    }

    /// Seen and clickable only while on; unseen, it keeps its room.
    private struct Shown: ViewModifier {
        let on: Bool

        func body(content: Content) -> some View {
            content.opacity(on ? 1 : 0).allowsHitTesting(on)
        }
    }
}

/// The selected session's details, on a card above the task bar, edged in
/// its state's colour, or its agent's while it works: long text is cut off,
/// and the full text is on hover.
/// It opens small, the state and one line, and shows as many whole lines as
/// fit. Its top edge drags it taller, as far as leaves the
/// cards their room, or shorter. The chevron, a double click on the edge or
/// a drag to the bottom minimizes it to one line of what the agent is
/// doing. The app keeps its height and whether it is minimized.
@MainActor
struct DetailsPanel: View {
    @Environment(Store.self) private var store
    /// Its height while open, in points.
    @AppStorage(DetailsPanel.heightKey) private var height = DetailsPanel.compact
    @AppStorage(DetailsPanel.minimizedKey) private var minimized = false
    /// Its height as drawn: less than `height` while the cards need the room.
    @State private var drawn: CGFloat = 0
    /// While the edge is dragged: the height drawn, and the height kept, as
    /// the drag began.
    @State private var dragFrom: (drawn: CGFloat, kept: Double)?
    @State private var overEdge = false

    static let heightKey = "detailsHeight"
    static let minimizedKey = "detailsMinimized"
    /// Its height until the edge is dragged: the state and one line, about a
    /// sixth of the half of the sidebar it took before it could be dragged.
    static let compact: Double = 60
    /// The least it opens to, the state and one line. A drag below `fold`
    /// minimizes it.
    private static let least: CGFloat = 58
    private static let fold: CGFloat = 44

    private var selected: Session? { store.selectedRow }

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: Theme.radius, style: .continuous)
        let outside = store.selectedOutside
        // Its state's colour, or its agent's while it works, as the
        // terminal's frame.
        let stateColor = outside == nil ? selected.flatMap { Look($0).color ?? Look.agentTint($0) } : nil
        Group {
            if minimized {
                summary(outside)
            } else if let o = outside {
                OutsideDetails(outside: o)
            } else if let s = selected {
                details(s)
            } else {
                HStack(alignment: .top, spacing: 6) {
                    Text("Pick a session to see its details.")
                        .font(Theme.font(12))
                        .foregroundStyle(Theme.muted)
                    Spacer(minLength: 4)
                    DetailsFold()
                }
                .buttonStyle(IconButtonStyle())
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            }
        }
        .padding(.horizontal, Theme.inset)
        .padding(.vertical, minimized ? 6 : 9)
        .frame(maxWidth: .infinity, minHeight: 0, maxHeight: minimized ? nil : CGFloat(height), alignment: .top)
        .background(GeometryReader { g in
            Color.clear
                .onAppear { drawn = g.size.height }
                .onChange(of: g.size.height) { drawn = g.size.height }
        })
        // Flat on the footer, its edge in the selected session's colour:
        // the colour, not a shadow, ties it to the selected card.
        .background(shape.fill(Theme.panel))
        .overlay(shape.strokeBorder(stateColor?.opacity(0.45) ?? Theme.edge, lineWidth: 1))
        .clipShape(shape)
        .overlay(alignment: .top) { edge }
        .padding(.horizontal, 10)
        .padding(.top, 6)
    }

    /// The top edge, a strip across the border: a drag makes the panel
    /// taller or shorter, and a double click minimizes it or brings it
    /// back. Its grip shows under the pointer.
    private var edge: some View {
        Capsule()
            .fill(Theme.muted.opacity(overEdge || dragFrom != nil ? 0.55 : 0))
            .frame(width: 32, height: 3)
            .padding(.bottom, 1)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottom)
            .contentShape(Rectangle())
            .frame(height: 10)
            .offset(y: -4)
            .onHover { inside in
                overEdge = inside
                if inside { NSCursor.resizeUpDown.push() } else { NSCursor.pop() }
            }
            .onDisappear { if overEdge { NSCursor.pop() } }
            .onTapGesture(count: 2) { withAnimation(.easeOut(duration: 0.15)) { minimized.toggle() } }
            // In the window's space, since the edge moves with the drag.
            .gesture(DragGesture(minimumDistance: 1, coordinateSpace: .global)
                .onChanged { drag(by: $0.translation.height) }
                .onEnded { _ in endDrag() })
            .accessibilityElement()
            .accessibilityLabel("Details height")
            .accessibilityValue(minimized ? "Minimized" : "\(Int(drawn)) points")
            .accessibilityAdjustableAction { direction in
                switch direction {
                case .increment: step(40)
                case .decrement: step(-40)
                @unknown default: break
                }
            }
    }

    private func drag(by dy: CGFloat) {
        let from = dragFrom ?? (drawn: drawn, kept: height)
        dragFrom = from
        let want = from.drawn - dy
        if want < Self.fold {
            minimized = true
        } else {
            minimized = false
            height = Double(max(want, Self.least))
        }
    }

    /// Keeps no more than the height drawn, which the cards' room may have
    /// cut short, or the one it had when a drag minimized it.
    private func endDrag() {
        guard let from = dragFrom else { return }
        height = minimized ? from.kept : min(height, Double(drawn))
        dragFrom = nil
    }

    /// VoiceOver's steps: taller or shorter, minimized below the least.
    private func step(_ by: CGFloat) {
        if minimized {
            if by > 0 { minimized = false }
        } else if drawn + by < Self.least {
            minimized = true
        } else {
            height = Double(drawn + by)
        }
    }

    /// The minimized panel's line: what the session needs from you, or the
    /// call its agent is making, or what it is doing.
    private func summary(_ outside: OutsideSession?) -> some View {
        HStack(spacing: 6) {
            if let o = outside {
                StateMark(look: Look(outside: o))
                line(o.doing, color: Theme.ink)
            } else if let s = selected {
                let look = Look(s)
                let own = Look.agentInk(s)
                StateMark(look: look, tint: Look.agentTint(s))
                if look.loud {
                    line(s.detail ?? look.label, color: Theme.needs)
                } else if let c = s.command, !c.isEmpty {
                    line(c, mono: true, color: own ?? Theme.ink)
                } else {
                    line(s.detail ?? Look.label(s), color: own ?? Theme.ink)
                }
            } else {
                line("No session picked")
            }
            Spacer(minLength: 4)
            DetailsFold()
        }
        .buttonStyle(IconButtonStyle())
    }

    /// While the session works, its state and every line about it but a
    /// warning take its agent's colour, as its card does.
    private func details(_ s: Session) -> some View {
        let look = Look(s)
        let own = Look.agentInk(s)
        let meta = own ?? Theme.muted
        return WholeLines(spacing: 4) {
            HStack(spacing: 6) {
                StateMark(look: look, tint: Look.agentTint(s))
                Text(Look.label(s))
                    .font(Theme.font(12.5, .bold))
                    .foregroundStyle(look.loud ? Theme.needs : own ?? Theme.ink)
                Spacer(minLength: 4)
                // Icons, so a narrow sidebar never cuts their words short; the
                // words are on hover and for VoiceOver. Quiet ones, muted
                // until the pointer is on them, so the panel's words lead.
                Button { store.show(s.id, focus: true) } label: { Image(systemName: "keyboard") }
                    .help("Type to it")
                    .accessibilityLabel("Type to it")
                if let cwd = s.cwd {
                    Button { store.reveal(cwd) } label: { Image(systemName: "folder") }
                        .help("Show the folder in Finder")
                        .accessibilityLabel("Show the folder in Finder")
                }
                if store.canPark { ParkButton(session: s) }
                DetailsFold()
            }
            .buttonStyle(IconButtonStyle())
            line(s.detail, color: look.loud ? Theme.needs : own ?? Theme.ink)
            ControlLines(session: s)
            line(s.command, mono: true, color: meta)
            line([s.profile, s.branch].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " · "), mono: true, color: meta)
            // Its tutor mode (docs/proposals/learning.md).
            line(s.tutor.map { $0 == "teach" ? "Teach mode: it leaves parts for you to write" : "Explain mode: it says why it does what it does" }, color: meta)
            line(s.cwd.map(Age.tilde), mono: true, color: meta)
            line(s.tokens?.breakdown, color: meta)
            // Its prompt-cache rebuilds, and what waking it costs once its
            // cache has run out (DESIGN §6.3).
            line(s.rebuilds?.summary, color: meta)
            line(s.cold.map { "Its cache has run out: \($0.words)" }, color: meta)
            // The versions its agent lock names, and what the last check
            // found (DESIGN §4.21).
            line(s.lock?.words ?? s.lock?.summary, color: meta)
            ForEach((s.subagents ?? []).prefix(3)) { h in
                line("↳ " + [h.type ?? "Helper", h.detail].compactMap { $0 }.joined(separator: " · "),
                     color: h.needsYou == true ? Theme.needs : meta)
            }
            if let extra = s.subagents.map({ $0.count - 3 }), extra > 0 {
                line("and \(extra) more helpers", color: meta)
            }
            ForEach((s.warnings ?? []).prefix(2), id: \.self) { w in
                line("⚠︎ " + w, color: Theme.sunInk)
            }
            ForEach((s.tail ?? []).suffix(2), id: \.self) { t in
                line(t, mono: true)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    /// One line of the panel, cut off with its full text on hover.
    @ViewBuilder private func line(_ text: String?, mono: Bool = false, color: Color = Theme.muted) -> some View {
        if let text, !text.isEmpty {
            Text(text)
                .font(.system(size: mono ? 10.5 : 12, design: mono ? .monospaced : .rounded))
                .foregroundStyle(color)
                .lineLimit(1)
                .truncationMode(.middle)
                .help(text)
        }
    }
}

/// The details panel's lines, down from the top, as many as fit whole: the
/// first that would be cut off, and every line after it, is left out, so
/// the panel never shows half a line, however tall it is.
struct WholeLines: Layout {
    var spacing: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = proposal.width ?? subviews.map { $0.sizeThatFits(.unspecified).width }.max() ?? 0
        let natural = heights(subviews, width).reduce(0, +) + spacing * CGFloat(max(subviews.count - 1, 0))
        return CGSize(width: width, height: min(natural, proposal.height ?? natural))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        var fits = true
        for (view, height) in zip(subviews, heights(subviews, bounds.width)) {
            fits = fits && y + height <= bounds.maxY + 0.5
            // A line left out goes far below, where the panel's clip hides it.
            view.place(at: CGPoint(x: bounds.minX, y: fits ? y : bounds.maxY + 1000),
                       proposal: ProposedViewSize(width: bounds.width, height: height))
            y += height + spacing
        }
    }

    private func heights(_ subviews: Subviews, _ width: CGFloat) -> [CGFloat] {
        subviews.map { $0.sizeThatFits(ProposedViewSize(width: width, height: nil)).height }
    }
}

/// The details panel's chevron, at the end of its first line: it minimizes
/// the panel to one line, or brings it back.
struct DetailsFold: View {
    @AppStorage(DetailsPanel.minimizedKey) private var minimized = false

    var body: some View {
        Button { withAnimation(.easeOut(duration: 0.15)) { minimized.toggle() } } label: {
            Image(systemName: minimized ? "chevron.up" : "chevron.down")
        }
        .help(minimized ? "Show the details" : "Minimize the details")
        .accessibilityLabel(minimized ? "Show the details" : "Minimize the details")
    }
}

/// The right-click menu.
@MainActor
private struct Actions: View {
    @Environment(Store.self) private var store
    let session: Session
    /// First or last in its group (SessionCard).
    let first: Bool
    let last: Bool

    var body: some View {
        let several = store.targets(for: session)
        if several.count > 1 {
            PickedActions(list: several)
        } else {
            one
        }
    }

    /// The menu bar's Session menu has the middle part in the same words
    /// and order (MenuBar.swift). A click on the card shows it and types to
    /// it, so the menu leaves that out.
    @ViewBuilder private var one: some View {
        Button("Rename…") { store.beginRename(session.id) }
        Button("Open in Ghostty") {
            store.show(session.id)
            store.popOut()
        }
        Button("Fork…") { store.beginFork(session) }
        Divider()
        ControlItems(session: session, canUp: !first, canDown: !last)
        Divider()
        Menu("Copy") {
            if let cwd = session.cwd {
                Button("Folder Path") { store.copy(cwd, what: "folder path") }
            }
            if let branch = session.branch, !branch.isEmpty {
                Button("Branch Name") { store.copy(branch, what: "branch name") }
            }
            Button("Session ID") { store.copy(session.id, what: "session ID") }
        }
        if let cwd = session.cwd {
            Button("Show in Finder") { store.reveal(cwd) }
        }
        Divider()
        GroupMenu(list: [session])
        LeadMenu(list: [session])
        Divider()
        Button("Close") { store.close(session) }
        CloseManyItems(session: session)
    }
}

/// What the sidebar puts first in the title bar, beside the traffic lights
/// and above the find field: the sun over the waves and the name Irie.
struct TitleName: View {
    var body: some View {
        HStack(spacing: 3) {
            SunMark().frame(width: 14, height: 14)
            BrandName(font: .system(size: 13, weight: .heavy, design: .rounded), maxWidth: 150)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(Brand.name)")
        .accessibilityAddTraits(.isHeader)
        // The gap to the counts, which are an item of their own.
        .padding(.trailing, 6)
        .fixedSize()
        // Where the name ends: the counts have the bar from there on.
        .background { TitleBarRoom.Probe(part: .name) }
    }
}

/// A count per state, in the title bar after Irie's name. A count shows the
/// first session, in list order, in that state. A parked session is out of
/// the way, so To verify leaves it out; it still counts when it needs you.
///
/// The bar judges an item by its whole width and moves one that doesn't fit
/// into its overflow menu, never offering it less room first, so the counts
/// and the VPN's shield used to go there together once the trod bot's moon
/// and a frozen count joined them. The row knows its room instead
/// (TitleBarRoom) and draws the fullest look that fits it (CountsFit).
@MainActor
struct Counts: View {
    @Environment(Store.self) private var store
    /// The look on show, from CountsFit.looks: the tightest until the room
    /// is known, so the item never starts wider than the bar has room for.
    @State private var look = CountsFit.looks.count - 1

    var body: some View {
        switch store.link {
        case .online:
            row(CountsFit.looks[min(look, CountsFit.looks.count - 1)])
                // Which look fits, tried out of sight against the room.
                // The row on show keeps its own width, so the item is as
                // wide as its look, and a drag of the sidebar's edge
                // changes it only where the look changes.
                .overlay(alignment: .leading) {
                    if let room = TitleBarRoom.shared.room {
                        ViewThatFits(in: .horizontal) {
                            ForEach(CountsFit.looks.indices, id: \.self) { i in
                                row(CountsFit.looks[i]).preference(key: CountsLook.self, value: i)
                            }
                        }
                        .frame(width: room, alignment: .leading)
                        .hidden()
                        .accessibilityHidden(true)
                    }
                }
                .onPreferenceChange(CountsLook.self) { i in
                    if let i, i != look { look = i }
                }
                // A new look has the bar measure the item again, which
                // brings it back should the bar have moved it into its
                // overflow menu meanwhile.
                .onChange(of: look) { TitleBarRoom.shared.rowChanged() }
        case .offline:
            Text("offline").font(Theme.font(11, .bold)).foregroundStyle(Theme.needs)
                .padding(.horizontal, 1)
                .fixedSize()
        case .connecting:
            EmptyView()
        }
    }

    /// The look that fits, from the counts tried out of sight.
    private struct CountsLook: PreferenceKey {
        static var defaultValue: Int? = nil
        static func reduce(value: inout Int?, nextValue: () -> Int?) { value = value ?? nextValue() }
    }

    /// The counts in one look: who needs you, works and waits to be
    /// verified, then the paused and the frozen, the trod bot's moon and
    /// the VPN's shield, which every look keeps.
    private func row(_ fit: CountsFit) -> some View {
        // The store works the counts out once a change (RowCounts), so a
        // row's news redraws the title bar only when a count moves: each
        // redraw lays its items out again.
        let c = store.counts
        return HStack(spacing: fit.capsules ? 6 : 5) {
            count(c.needs, mark: .needs, color: Theme.needs, label: "need you", fit)
            count(c.working, mark: .working, color: Theme.ink, label: "working", fit)
            if !store.closeWhenDone {
                count(c.done, mark: .done, color: Look.doneColor, label: "to verify, not yet seen", fit)
            }
            if fit.held, c.paused.count > 0 {
                count(c.paused, mark: .paused, color: Theme.paused, label: "paused", fit)
            }
            if fit.held, c.frozen.count > 0 {
                count(c.frozen, mark: .frozen, color: Theme.frozen, label: "frozen", fit)
            }
            if fit.moon, let t = store.trod {
                trod(t, fit)
            }
            if let v = store.vpn {
                vpnMark(v, fit)
            }
        }
        // A point either side keeps the capsules' edges whole.
        .padding(.horizontal, 1)
        .fixedSize()
    }

    /// A mark's ground: a capsule with room to spare, none when tight.
    private func ground<V: View>(_ mark: V, _ color: Color, fill: Double = 0.12, edge: Double = 0.4, _ fit: CountsFit) -> some View {
        mark
            .padding(.vertical, 1.5)
            .background(Capsule().fill(color.opacity(fit.capsules ? fill : 0)))
            .overlay(Capsule().strokeBorder(color.opacity(fit.capsules ? edge : 0), lineWidth: 1))
    }

    /// The trod bot within its hours (DESIGN §4.10): a moon, in the accent
    /// while it steps in, muted while you are at the Mac or the plan's use
    /// stops it.
    private func trod(_ t: TrodShift, _ fit: CountsFit) -> some View {
        let works = (t.away ?? false) && !(t.capped ?? false)
        var words = "Trod bot"
        if let u = t.until { words += " until " + u.formatted(date: .omitted, time: .shortened) }
        switch (t.capped ?? false, t.away ?? false) {
        case (true, _): words += ": your plan is as full as it may get, so it sends nothing on"
        case (false, true): words += ": you’re away, so it keeps your sessions going"
        default: words += ": it steps in once you’ve been away for a while"
        }
        if t.awake ?? false { words += ", and keeps the Mac awake" }
        if t.hand ?? false { words += ", started by you, until no session has work left" }
        let color = works ? Theme.accent : Theme.muted
        let moon = Image(systemName: "moon.stars")
            .font(Theme.font(10, .bold))
            .foregroundStyle(color)
            .padding(.horizontal, fit.capsules ? 5 : 1)
        return ground(moon, color, fit)
            .help(words)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(words)
    }

    /// The VPN (DESIGN §4.18), whichever vpn.provider names: a shield,
    /// green while connected, yellow while it comes or goes, red in error
    /// or while lockdown blocks the network, and muted when off. A click
    /// says the state in a notice; Plugins › VPN changes it.
    private func vpnMark(_ v: VPNMark, _ fit: CountsFit) -> some View {
        let color: Color
        switch v.state {
        case "connected": color = Theme.done
        case "connecting", "disconnecting": color = Theme.paused
        case "error": color = Theme.needs
        default: color = (v.blocked ?? false) ? Theme.needs : Theme.muted
        }
        return Button { Task { _ = await store.input(":vpn") } } label: {
            let shield = Image(systemName: v.state == "connected" ? "lock.shield" : "shield.slash")
                .font(Theme.font(10, .bold))
                .foregroundStyle(color)
                .padding(.horizontal, fit.capsules ? 5 : 1)
            ground(shield, color, fit)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .help(v.text)
        .accessibilityLabel(v.text)
    }

    /// A count of the sessions in some states, with their mark, which shows
    /// the first such session. It is drawn as a chip rather than a button, so
    /// the title bar puts no bezel round it; VoiceOver still finds a button.
    /// A look without zeros leaves a count of none out.
    @ViewBuilder
    private func count(_ tally: RowCounts.Tally, mark: Look, color: Color, label: String, _ fit: CountsFit) -> some View {
        if fit.zeros || tally.count > 0 {
            let go = { if let first = tally.first { store.show(first) } }
            let none = tally.count == 0
            let chip = HStack(spacing: fit.capsules ? 3 : 2) {
                StateMark(look: mark, size: 10)
                // Two digits' width in a capsule, so a tenth session doesn't
                // push the others.
                Text("\(tally.count)").font(Theme.font(10.5, .bold)).monospacedDigit()
                    .frame(minWidth: fit.capsules ? 12 : nil)
            }
            .foregroundStyle(color)
            .padding(.horizontal, fit.capsules ? 4 : 1)
            ground(chip, color, fill: none ? 0.05 : 0.12, edge: none ? 0.15 : 0.4, fit)
                .opacity(none ? 0.5 : 1)
                .contentShape(Capsule())
                .onTapGesture { go() }
                .help("\(tally.count) \(label)")
                .accessibilityElement(children: .ignore)
                .accessibilityLabel("\(tally.count) \(label)")
                .accessibilityAddTraits(.isButton)
                .accessibilityAction { go() }
        }
    }
}

/// One look of the title bar's counts (Counts), from the fullest, which a
/// bar with room to spare draws, to tighter ones for a narrow sidebar.
/// Every look keeps the VPN's shield.
struct CountsFit {
    /// Each count, the moon and the shield in a capsule; without, a mark
    /// and its number close together on the bar's own ground.
    var capsules = true
    /// A count of none, faint, which keeps the others in their places;
    /// without, it goes, and the rest close up.
    var zeros = true
    /// The trod bot's moon, while it is within its hours.
    var moon = true
    /// The paused and the frozen, when there are any.
    var held = true

    /// The looks the bar tries, fullest first, giving up what tells least
    /// before what tells more: the capsules, which tell nothing; the moon,
    /// since a card the bot sent on still carries its boot print; the faint
    /// zeros, which only keep places; then the paused and the frozen,
    /// leaving who needs you, works and waits, and the shield. Widths
    /// measured offscreen: the fullest is 209 points with a count of each
    /// main state, 8 frozen, the moon and the shield, and 257 at most; the
    /// tightest is at most 112, under the 118 a sidebar at its narrowest
    /// leaves the counts.
    static let looks = [
        CountsFit(),
        CountsFit(capsules: false),
        CountsFit(capsules: false, moon: false),
        CountsFit(capsules: false, zeros: false, moon: false),
        CountsFit(capsules: false, zeros: false, moon: false, held: false),
    ]
}

/// How wide the title bar lets the counts be: from the end of Irie's name
/// to the sidebar's far edge, less the bar's gap between two items and its
/// inset at that edge, 8 points each in macOS 14's compact bar. Measured
/// in a bar drawn offscreen: a 319-point sidebar gives the counts 178
/// points, 260 gives 119 and 420 gives 279; with the layout reversed, where
/// a spacer comes before the name, 319 gives 239. Both ends are read off
/// the window, so a longer name, wider window buttons or the layout
/// reversed move them, and a drag of the sidebar's edge changes the room
/// as it goes.
@MainActor @Observable
final class TitleBarRoom {
    static let shared = TitleBarRoom()
    /// The bar's gap between two items and its inset at the far edge, and a
    /// point to spare for a half-point edge.
    static let gaps: CGFloat = 17

    /// From the sidebar's near edge to the end of the name, and the
    /// sidebar's width, once both are laid out in one window.
    private(set) var nameEnd: CGFloat?
    private(set) var sidebarWidth: CGFloat?
    @ObservationIgnored private weak var name: NSView?
    @ObservationIgnored private weak var sidebar: NSView?

    /// The counts' width, or nil before the window has laid both ends out,
    /// or once the name read last has left the window on screen: counts
    /// made afresh, as the layout reverses, wait for their own name rather
    /// than pick a look by the bar the old name stood in.
    var room: CGFloat? {
        guard let n = nameEnd, let w = sidebarWidth, name?.window?.isVisible == true else { return nil }
        return max(0, (w - n - Self.gaps).rounded(.down))
    }

    fileprivate func found(_ view: NSView, as part: Probe.Part) {
        // Only a window on screen: one `--snapshot` drew before, ordered
        // out but still holding its bar, tells too, and each word from it
        // would undo the window's own.
        guard view.window?.isVisible == true else { return }
        switch part {
        case .name:
            // A name drawn afresh, as the layout reverses, may end
            // elsewhere: until it is read, there is no room to go by.
            if name !== view {
                if name?.window?.isVisible != true { nameEnd = nil }
                name = view
            }
        case .sidebar:
            if sidebar !== view {
                if sidebar?.window?.isVisible != true { sidebarWidth = nil }
                sidebar = view
            }
        }
        measure()
    }

    /// The counts changed look: the bar measures its items again at the run
    /// loop's next turn, once SwiftUI has laid the row out anew, and again a
    /// moment later in case its drawing came later still.
    fileprivate func rowChanged() {
        RunLoop.main.perform(inModes: [.common]) { [weak self] in
            MainActor.assumeIsolated { self?.remeasure() }
        }
        CFRunLoopWakeUp(CFRunLoopGetMain())
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.15) { [weak self] in
            MainActor.assumeIsolated { self?.remeasure() }
        }
    }

    /// Has the bar measure its items again. In the bar an item's size is
    /// followed by itself, but an item the bar moved into its overflow
    /// menu stays there, however small it gets, until it is measured
    /// afresh, as the end of a drag that narrows the sidebar can leave the
    /// counts: the bar lays out before the row hears of the new room. Found
    /// offscreen, where nothing else brought it back; each item keeps its
    /// size, so nothing else moves.
    private func remeasure() {
        guard let bar = (name?.window ?? WindowPanes.window)?.toolbar else { return }
        for item in bar.items { item.view?.invalidateIntrinsicContentSize() }
    }

    /// Reads both ends off the window, when the name and the sidebar are in
    /// the same one: `--snapshot` makes a window after another.
    private func measure() {
        guard let name, let sidebar, let window = name.window, window === sidebar.window else { return }
        let n = name.convert(name.bounds, to: nil), s = sidebar.convert(sidebar.bounds, to: nil)
        guard n.width > 0, s.width > 0 else { return }
        let end = n.maxX - s.minX
        if end != nameEnd { nameEnd = end }
        if s.width != sidebarWidth { sidebarWidth = s.width }
    }

    /// Tells the room where its view lies: as it comes into a window, and
    /// whenever it or a view holding it moves or changes size, as the bar
    /// lays its items out and the sidebar's edge is dragged.
    struct Probe: NSViewRepresentable {
        enum Part { case name, sidebar }
        let part: Part

        func makeNSView(context _: Context) -> NSView { Edge(part: part) }
        func updateNSView(_: NSView, context _: Context) {}

        private final class Edge: NSView {
            let part: Part
            private var watching: [NSObjectProtocol] = []
            private var told: NSSize?

            init(part: Part) {
                self.part = part
                super.init(frame: .zero)
            }

            required init?(coder _: NSCoder) { nil }

            override func hitTest(_: NSPoint) -> NSView? { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                let centre = NotificationCenter.default
                for w in watching { centre.removeObserver(w) }
                watching = []
                guard window != nil else { return }
                // Each view up to the window's own: the bar moves the item
                // that holds the name, and the split view the sidebar.
                var up = superview
                while let v = up {
                    watching.append(centre.addObserver(forName: NSView.frameDidChangeNotification, object: v, queue: .main) { [weak self] _ in
                        MainActor.assumeIsolated { self?.tell() }
                    })
                    up = v.superview
                }
                tell()
            }

            override func setFrameSize(_ size: NSSize) {
                super.setFrameSize(size)
                // The bar sets an item's size again as it lays out, the
                // same size or not: only a new one is news.
                guard size != told else { return }
                told = size
                tell()
            }

            /// Once the bar or the split view has placed what holds it: at
            /// the run loop's next turn, woken for it, since a report made
            /// as the window lays out would otherwise wait for an event. A
            /// block on the run loop rather than the main queue, which
            /// `--snapshot`'s run loop never drains while it draws.
            private func tell() {
                RunLoop.main.perform(inModes: [.common]) { [weak self] in
                    MainActor.assumeIsolated {
                        guard let self else { return }
                        TitleBarRoom.shared.found(self, as: self.part)
                    }
                }
                CFRunLoopWakeUp(CFRunLoopGetMain())
            }
        }
    }
}

/// "Find a session". ⌘F comes here; Esc clears it and goes back to the list.
@MainActor
private struct FindField: View {
    @Environment(Store.self) private var store
    @FocusState private var focused: Bool

    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: "magnifyingglass")
                .font(.system(size: 11))
                .foregroundStyle(Theme.muted)
                .accessibilityHidden(true)
            TextField("Find a session", text: Bindable(store).filter)
                .textFieldStyle(.plain)
                .font(Theme.font(12.5))
                .focused($focused)
                .onExitCommand {
                    store.filter = ""
                    store.focusSidebar += 1
                }
            Button { store.filter = "" } label: { Image(systemName: "xmark.circle.fill") }
                .buttonStyle(.plain)
                .foregroundStyle(Theme.muted)
                .opacity(store.filter.isEmpty ? 0 : 1)
                .disabled(store.filter.isEmpty)
                .help("Clear")
                .accessibilityLabel("Clear the search")
        }
        .padding(.horizontal, Theme.inset)
        .padding(.vertical, 4)
        .background(RoundedRectangle(cornerRadius: Theme.radius, style: .continuous).fill(Theme.field))
        .overlay(
            RoundedRectangle(cornerRadius: Theme.radius, style: .continuous)
                .strokeBorder(focused ? Theme.accent : Theme.edge, lineWidth: focused ? 1.5 : 1)
        )
        .padding(10)
        .onChange(of: store.focusFind) { focused = true }
    }
}

private struct Hint: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.system(size: 12.5)).foregroundStyle(Theme.muted)
            .padding(14)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }
}

enum Age {
    static func short(_ d: Date, now: Date) -> String {
        let s = max(0, Int(now.timeIntervalSince(d)))
        switch s {
        case ..<60: return "now"
        case ..<3600: return "\(s / 60)m"
        case ..<86400: return "\(s / 3600)h"
        default: return "\(s / 86400)d"
        }
    }

    /// "3 minutes ago", for VoiceOver: "3m" would be read as metres.
    static func spoken(_ d: Date, now: Date) -> String {
        relative.localizedString(for: d, relativeTo: now)
    }

    /// Made once: a formatter is slow to make, and every card's drawing
    /// asked for one.
    private static let relative: RelativeDateTimeFormatter = {
        let f = RelativeDateTimeFormatter()
        f.unitsStyle = .full
        return f
    }()

    static func tilde(_ path: String) -> String {
        let home = NSHomeDirectory()
        return path.hasPrefix(home + "/") ? "~" + path.dropFirst(home.count) : path
    }
}
