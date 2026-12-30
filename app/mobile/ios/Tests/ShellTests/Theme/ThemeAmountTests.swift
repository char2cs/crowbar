import XCTest

@testable import Crowbar

final class ThemeAmountTests: XCTestCase {
  private let amount = ThemeAmount(value: 0.5, least: 0.25, most: 0.75, step: 0.125)

  func testAShareIsAValueOnAStep() {
    let cases: [(Double, Double)] = [
      (-1, 0.25), (0, 0.25), (0.1, 0.25), (0.2, 0.375), (0.5, 0.5), (2, 0.75),
    ]
    for (share, value) in cases {
      XCTAssertEqual(amount.value(at: share), value, accuracy: 1e-9)
    }
    XCTAssertEqual(amount.share, 0.5)
    XCTAssertEqual(amount.steps, 4)
  }

  func testStepsStopAtTheEnds() {
    let cases: [(Double, Double)] = [(1, 0.625), (-1, 0.375), (9, 0.75), (-9, 0.25)]
    for (steps, value) in cases {
      XCTAssertEqual(amount.value(steps: steps), value)
    }
    XCTAssertEqual(amount.stepped(.increment), 0.625)
    XCTAssertEqual(amount.stepped(.decrement), 0.375)
    XCTAssertEqual(ThemeAmount(value: 1, least: 1, most: 1, step: 0).share, 0)
  }
}
