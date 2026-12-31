import UIKit

enum ElementState: String, Decodable, CaseIterable {
  case selected, disabled

  var trait: UIAccessibilityTraits {
    switch self {
    case .selected: .selected
    case .disabled: .notEnabled
    }
  }
}
