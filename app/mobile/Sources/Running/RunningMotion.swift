import UIKit

enum RunningMotion {
  case spring, fade

  @MainActor
  static func chosen() -> Self {
    UIAccessibility.isReduceMotionEnabled ? .fade : .spring
  }
}
