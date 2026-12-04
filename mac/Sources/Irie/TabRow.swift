import SwiftUI

// What every row of tabs or chips shares (Roots' components §3.13): a
// picked label that turns heavier without widening its tab, so nothing
// after it moves (principles §2.3).

extension Text {
    /// The label as wide as its picked, heavier self, picked or not: a
    /// hidden copy in the picked style sets the width, and the label is
    /// drawn over it in its own. `style` styles a copy, picked or not.
    /// Ariakit's tabs (MIT) keep their width the same way, with a hidden
    /// bold copy of the label (PROVENANCE.md).
    func steady(on: Bool, _ style: @escaping (Text, Bool) -> Text) -> some View {
        ZStack {
            style(self, true).hidden().accessibilityHidden(true)
            style(self, on)
        }
        .lineLimit(1)
        .fixedSize()
    }
}

/// A row of chips too narrow for them all, as a code card's files or the
/// spaces are (Roots' principles §2.8, components §3.13). It scrolls with
/// no scrollbar, and each side where chips hide fades and gets a chevron
/// that pages that way; a chevron goes once its side has nothing left. Each
/// chip is marked with `rowItem(_:)`. The picked one comes fully into view,
/// clear of the fade, whenever the pick changes, as a file an agent opens
/// at the row's end does; so does `reveal` whenever it is set. Roots'
/// gallery does the same on the web (web/components.js), after Ariakit's
/// tabs (MIT).
@MainActor
struct OverflowRow<Content: View>: View {
    /// The picked chip's id.
    let picked: String?
    /// What the chips are, to name the chevrons: "Previous files".
    let what: String
    /// A chip to bring into view as well, once set: + while a drag holds a
    /// card.
    var reveal: String? = nil
    /// The chevrons' colours.
    var look = OverflowLook.palette
    @ViewBuilder let content: () -> Content

    @Environment(\.accessibilityReduceMotion) private var still
    /// Each chip's frame among the chips, which scrolling leaves alone.
    @State private var frames: [String: CGRect] = [:]
    /// The row's width, and whether chips hide before and after it.
    @State private var width: CGFloat = 0
    @State private var lead = false
    @State private var trail = false
    /// A chip to bring into view once it is drawn.
    @State private var pending: String?
    @State private var spot = RowSpot()

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView(.horizontal, showsIndicators: false) {
                content()
                    .coordinateSpace(.named(RowSpace.chips))
                    .background(GeometryReader { g in
                        Color.clear.preference(key: RowChipsFrame.self, value: g.frame(in: .named(RowSpace.row)))
                    })
            }
            .coordinateSpace(.named(RowSpace.row))
            .background(GeometryReader { g in Color.clear.preference(key: RowWidth.self, value: g.size.width) })
            .onPreferenceChange(RowChipFrames.self) { all in
                // A chip being revealed that grows, as + does into New
                // Space once a drag takes hold, comes into view again.
                if let reveal, pending == nil, all[reveal] != frames[reveal] { pending = reveal }
                frames = all
                edges()
                settle(proxy)
            }
            .onPreferenceChange(RowChipsFrame.self) { f in
                guard let f else { return }
                spot.chips = f
                edges()
            }
            .onPreferenceChange(RowWidth.self) { w in
                guard let w, w != width else { return }
                width = w
                edges()
                settle(proxy)
            }
            .mask { fades }
            .overlay(alignment: .leading) {
                if lead { RowChevron(back: true, what: what, look: look) { page(proxy, back: true) } }
            }
            .overlay(alignment: .trailing) {
                if trail { RowChevron(back: false, what: what, look: look) { page(proxy, back: false) } }
            }
            .onChange(of: picked) {
                pending = picked
                settle(proxy)
            }
            .onChange(of: reveal) {
                guard let reveal else { return }
                pending = reveal
                settle(proxy)
            }
            .onAppear {
                pending = picked
                settle(proxy)
            }
        }
    }

    /// Opaque but where chips hide, where it fades out toward the edge.
    private var fades: some View {
        let f = min(OverflowRows.fade, width / 3)
        return HStack(spacing: 0) {
            LinearGradient(colors: [.black.opacity(lead ? 0 : 1), .black], startPoint: .leading, endPoint: .trailing)
                .frame(width: f)
            Rectangle()
            LinearGradient(colors: [.black, .black.opacity(trail ? 0 : 1)], startPoint: .leading, endPoint: .trailing)
                .frame(width: f)
        }
    }

    /// Where the chips are clear of the fades, among the chips, as the row
    /// is scrolled now.
    private var clear: ClosedRange<CGFloat> { clear(lead: lead, trail: trail) }

    private func clear(lead: Bool, trail: Bool) -> ClosedRange<CGFloat> {
        let start = -spot.chips.minX
        let from = start + (lead ? OverflowRows.fade : 0)
        return from...max(from, start + width - (trail ? OverflowRows.fade : 0))
    }

    /// Which sides hide chips, as the row is scrolled now.
    private func edges() {
        let l = spot.chips.minX < -0.5, t = spot.chips.maxX > width + 0.5
        if l != lead { lead = l }
        if t != trail { trail = t }
        if Snapshot.running {
            OverflowRows.drawn[what] = .init(chips: frames, picked: picked, clear: clear(lead: l, trail: t), lead: l, trail: t,
                                             before: -spot.chips.minX, after: spot.chips.maxX - width)
        }
    }

    /// Brings the chip waiting for it into view, clear of the fades, once
    /// it is drawn; one in view already stays where it is.
    private func settle(_ proxy: ScrollViewProxy) {
        guard let id = pending, let f = frames[id], width > 0 else { return }
        pending = nil
        let c = clear
        if f.minX >= c.lowerBound - 0.5 && f.maxX <= c.upperBound + 0.5 { return }
        scroll(proxy, to: id, frame: f, first: f.minX < c.lowerBound)
    }

    /// A chevron's page: the chip cut off on its side comes to the other,
    /// so a page is a row's width less the fades.
    private func page(_ proxy: ScrollViewProxy, back: Bool) {
        let c = clear
        let chips = frames.sorted { $0.value.minX < $1.value.minX }
        if back, let cut = chips.last(where: { $0.value.minX < c.lowerBound - 0.5 }) {
            scroll(proxy, to: cut.key, frame: cut.value, first: false)
        } else if !back, let cut = chips.first(where: { $0.value.maxX > c.upperBound + 0.5 }) {
            scroll(proxy, to: cut.key, frame: cut.value, first: true)
        }
    }

    /// Scrolls a chip, at f among the chips, to just inside the fade on the
    /// side first says, the start or the end; or, when less than a fade's
    /// worth would hide past it, as + after the last space would, all the
    /// way, so no chevron is left over a sliver. scrollTo puts the chip's
    /// anchor on the row's own, so the anchor that sets its edge `inset` in
    /// from the row's edge is that far along the room the chip leaves.
    private func scroll(_ proxy: ScrollViewProxy, to id: String, frame f: CGRect, first: Bool) {
        let fade = OverflowRows.fade
        let past = first ? f.minX : spot.chips.width - f.maxX
        let inset = past < 2 * fade ? past : fade
        let room = width - f.width
        let x = room <= 0 ? 0 : min(max((first ? inset : room - inset) / room, 0), 1)
        withAnimation(still || Snapshot.running ? nil : .easeOut(duration: 0.2)) {
            proxy.scrollTo(id, anchor: UnitPoint(x: x, y: 0.5))
        }
    }
}

extension View {
    /// A chip of an OverflowRow, by its id: the row knows where it is, to
    /// bring it into view and to page past it.
    func rowItem(_ id: String) -> some View {
        background(GeometryReader { g in
            Color.clear.preference(key: RowChipFrames.self, value: [id: g.frame(in: .named(RowSpace.chips))])
        })
        .id(id)
    }
}

/// The colours of an overflowing row's chevrons: by default Roots' panel,
/// edge, ink and hover, as the gallery's; a code card's from its theme.
struct OverflowLook {
    var fill, edge, ink, hover: Color

    @MainActor static var palette: OverflowLook {
        OverflowLook(fill: Theme.panel, edge: Theme.edge, ink: Theme.ink, hover: Theme.hover)
    }
}

/// What every overflowing row shares: how far in its fades reach, and,
/// for `--snapshot`'s checks (Snapshot.swift), what each drew last, by
/// what its chips are: each chip's frame, the picked one, the part clear of
/// the fades, the sides that hide chips and how much hides there.
@MainActor
enum OverflowRows {
    /// How far in from each side where chips hide the fade reaches.
    static let fade: CGFloat = 32

    struct Drawn {
        var chips: [String: CGRect]
        var picked: String?
        var clear: ClosedRange<CGFloat>
        var lead, trail: Bool
        var before, after: CGFloat
    }
    static var drawn: [String: Drawn] = [:]
}

/// A chevron over an overflowing row's side: a click pages that way.
private struct RowChevron: View {
    let back: Bool
    let what: String
    let look: OverflowLook
    let action: () -> Void
    @State private var hovering = false

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: 6, style: .continuous)
        let name = back ? "Previous \(what)" : "Next \(what)"
        Button(action: action) {
            Image(systemName: back ? "chevron.left" : "chevron.right")
                .font(.system(size: 10, weight: .semibold))
                .frame(width: 22, height: 22)
                .background {
                    shape.fill(look.fill)
                    if hovering { shape.fill(look.hover) }
                }
                .overlay(shape.strokeBorder(look.edge, lineWidth: 1))
                .contentShape(shape)
        }
        .buttonStyle(.plain)
        .foregroundStyle(look.ink)
        .onHover { hovering = $0 }
        .help(name)
        .accessibilityLabel(name)
    }
}

/// Where an OverflowRow is scrolled to, kept out of SwiftUI's sight, so a
/// scroll draws nothing anew but the fades as they come and go.
private final class RowSpot {
    /// The chips' frame in the row: at -x once scrolled x along.
    var chips: CGRect = .zero
}

private enum RowSpace {
    static let row = "overflowRow.row"
    static let chips = "overflowRow.chips"
}

private struct RowChipFrames: PreferenceKey {
    static var defaultValue: [String: CGRect] { [:] }
    static func reduce(value: inout [String: CGRect], nextValue: () -> [String: CGRect]) { value.merge(nextValue()) { $1 } }
}

private struct RowChipsFrame: PreferenceKey {
    static var defaultValue: CGRect? { nil }
    static func reduce(value: inout CGRect?, nextValue: () -> CGRect?) { value = value ?? nextValue() }
}

private struct RowWidth: PreferenceKey {
    static var defaultValue: CGFloat? { nil }
    static func reduce(value: inout CGFloat?, nextValue: () -> CGFloat?) { value = value ?? nextValue() }
}
