import UIKit

struct Haptics {
  var impact: (UIImpactFeedbackGenerator.FeedbackStyle) -> Void
  var selection: () -> Void

  static let system = Haptics(
    impact: { UIImpactFeedbackGenerator(style: $0).impactOccurred() },
    selection: { UISelectionFeedbackGenerator().selectionChanged() }
  )

  func tap() {
    impact(.light)
  }

  func lift() {
    impact(.medium)
  }

  func select() {
    selection()
  }
}
