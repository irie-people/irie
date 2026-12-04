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
