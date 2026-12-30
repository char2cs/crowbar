import XCTest

@testable import Crowbar

final class PathTokensTests: XCTestCase {
  private struct Case {
    let text: String
    let command: Character
    let numbers: [Double]?
  }

  private let cases = [
    Case(text: "M1,2", command: "M", numbers: [1, 2]),
    Case(text: " m-1-2", command: "m", numbers: [-1, -2]),
    Case(text: "L.5.25", command: "L", numbers: [0.5, 0.25]),
    Case(text: "l1 \n 2", command: "l", numbers: [1, 2]),
    Case(text: "A8 8 0 013 4", command: "A", numbers: [8, 8, 0, 0, 1, 3, 4]),
    Case(text: "M1", command: "M", numbers: nil),
  ]

  func testNumbersAreReadHoweverTightTheyStand() {
    for item in cases {
      var tokens = PathTokens(item.text)
      XCTAssertEqual(tokens.command(), item.command)
      let count = item.numbers?.count ?? 2
      XCTAssertEqual(tokens.numbers(count, for: item.command), item.numbers, item.text)
      XCTAssertNil(tokens.command())
    }
  }
}
