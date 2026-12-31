import UIKit

enum ElementRole: String, Decodable, CaseIterable {
  case button, heading, text, field, search, tab, image

  var trait: UIAccessibilityTraits {
    switch self {
    case .button, .tab: .button
    case .heading: .header
    case .text: .staticText
    case .field: []
    case .search: .searchField
    case .image: .image
    }
  }

  var hint: String? { self == .field ? "Text field. Double tap to edit." : nil }
}
