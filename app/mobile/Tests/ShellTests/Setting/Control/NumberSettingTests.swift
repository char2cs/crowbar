import XCTest

@testable import Crowbar

final class NumberSettingTests: XCTestCase {
  private struct Case {
    let value: Double
    let step: Double
    let less: Double?
    let more: Double?
  }

  func testAStepStaysBetweenTheLeastAndTheMostAndIsRound() {
    let cases = [
      Case(value: 1.1, step: 0.1, less: 1, more: 1.2),
      Case(value: 1, step: 0.1, less: nil, more: 1.1),
      Case(value: 2, step: 0.1, less: 1.9, more: nil),
      Case(value: 1.95, step: 0.25, less: 1.7, more: 2),
    ]
    for item in cases {
      let setting = setting(item.value, step: item.step)
      XCTAssertEqual(setting.less, item.less.map { .set(id: "one", value: .number($0)) })
      XCTAssertEqual(setting.more, item.more.map { .set(id: "one", value: .number($0)) })
    }
  }

  func testANumberHasAsManyDigitsAsItsStep() {
    let cases: [(Double, Int)] = [(1, 0), (0.5, 1), (0.25, 2)]
    for (step, digits) in cases {
      let words = 1.5.formatted(.number.precision(.fractionLength(digits)))
      XCTAssertEqual(setting(1.5, step: step).words, words)
    }
  }

  private func setting(
    _ value: Double,
    step: Double
  ) -> NumberSetting {
    NumberSetting(id: "one", label: "One", value: value, least: 1, most: 2, step: step)
  }
}
