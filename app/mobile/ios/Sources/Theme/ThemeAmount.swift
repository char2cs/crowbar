import SwiftUI

struct ThemeAmount: Decodable, Equatable {
  let value: Double
  let least: Double
  let most: Double
  let step: Double

  var share: Double { most > least ? (value - least) / (most - least) : 0 }
  var steps: Double { step > 0 ? ((most - least) / step).rounded() : 1 }
  var words: String { share.formatted(.percent.precision(.fractionLength(0))) }

  func value(at share: Double) -> Double {
    let raw = least + min(1, max(0, share)) * (most - least)
    guard step > 0 else { return raw }
    return min(most, least + ((raw - least) / step).rounded() * step)
  }

  func value(steps: Double) -> Double {
    min(most, max(least, value + steps * step))
  }

  func stepped(_ direction: AccessibilityAdjustmentDirection) -> Double {
    value(steps: direction == .increment ? 1 : -1)
  }
}
