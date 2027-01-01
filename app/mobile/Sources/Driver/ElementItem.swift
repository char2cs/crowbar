import UIKit

struct ElementItem: Decodable, Equatable {
  let id: String
  let frame: Frame
  let label: String
  let role: ElementRole
  let value: String?
  let states: [ElementState]

  var traits: UIAccessibilityTraits {
    states.map(\.trait).reduce(into: role.trait) { $0.insert($1) }
  }

  private var expansion: UIAccessibility.ExpandedStatus {
    states.lazy.compactMap(\.expansion).first ?? .unsupported
  }

  @MainActor
  func dress(_ element: UIAccessibilityElement) {
    element.accessibilityIdentifier = id
    element.accessibilityFrameInContainerSpace = frame.rect
    element.accessibilityLabel = label
    element.accessibilityValue = value
    element.accessibilityTraits = traits
    element.accessibilityHint = role.hint
    element.accessibilityExpandedStatus = expansion
  }
}
