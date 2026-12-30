import UIKit

enum ElementRole: String, Decodable, CaseIterable {
  case button, heading, text, field, tab, image

  var trait: UIAccessibilityTraits {
    switch self {
    case .button, .tab: .button
    case .heading: .header
    case .text: .staticText
    case .field: .searchField
    case .image: .image
    }
  }
}
