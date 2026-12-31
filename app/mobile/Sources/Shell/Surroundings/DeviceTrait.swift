import GameController
import UIKit

enum DeviceTrait: String, Encodable, CaseIterable {
  case increasedContrast, boldText, reducedMotion, hardwareKeyboard

  @MainActor
  func isOn(_ traits: UITraitCollection) -> Bool {
    switch self {
    case .increasedContrast: traits.accessibilityContrast == .high
    case .boldText: traits.legibilityWeight == .bold
    case .reducedMotion: UIAccessibility.isReduceMotionEnabled
    case .hardwareKeyboard: GCKeyboard.coalesced != nil
    }
  }
}
