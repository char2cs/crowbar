import Foundation

struct NumberSetting: Decodable, Equatable {
  private static let mostDigits = 4
  private static let ten = 10.0
  private static let near = 1e-6

  let id: String
  let label: String
  let value: Double
  let least: Double
  let most: Double
  let step: Double

  var words: String { value.formatted(.number.precision(.fractionLength(digits))) }
  var less: Message? { message(steps: -1) }
  var more: Message? { message(steps: 1) }

  private var digits: Int {
    let fits = (0..<Self.mostDigits)
      .first { digits in
        let whole = step * pow(Self.ten, Double(digits))
        return abs(whole - whole.rounded()) < Self.near
      }
    return fits ?? Self.mostDigits
  }

  private func message(steps: Double) -> Message? {
    let whole = pow(Self.ten, Double(digits))
    let next = ((value + steps * step) * whole).rounded() / whole
    let kept = min(most, max(least, next))
    return kept == value ? nil : .set(id: id, value: .number(kept))
  }
}
