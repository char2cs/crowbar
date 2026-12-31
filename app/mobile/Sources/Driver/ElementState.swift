import UIKit

enum ElementState: String, Decodable, CaseIterable {
  case selected, disabled, expanded, collapsed

  var trait: UIAccessibilityTraits {
    switch self {
    case .selected: .selected
    case .disabled: .notEnabled
    case .expanded, .collapsed: []
    }
  }

  var expansion: UIAccessibility.ExpandedStatus? {
    switch self {
    case .expanded: .expanded
    case .collapsed: .collapsed
    case .selected, .disabled: nil
    }
  }
}
