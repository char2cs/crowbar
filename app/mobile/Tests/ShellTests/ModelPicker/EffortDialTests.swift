import XCTest

@testable import Crowbar

final class EffortDialTests: XCTestCase {
  private struct Case {
    let position: CGFloat
    let width: CGFloat
    let place: Int
  }

  private let dial = EffortDial(levels: ["low", "medium", "high", "most"], chosen: "medium")

  func testAPlaceOnTheBarIsALevel() {
    let cases = [
      Case(position: -5, width: 400, place: 0),
      Case(position: 0, width: 400, place: 0),
      Case(position: 99, width: 400, place: 0),
      Case(position: 100, width: 400, place: 1),
      Case(position: 399, width: 400, place: 3),
      Case(position: 900, width: 400, place: 3),
      Case(position: 50, width: 0, place: 0),
    ]
    for item in cases {
      XCTAssertEqual(dial.place(at: item.position, of: item.width), item.place)
    }
    XCTAssertEqual(EffortDial(levels: [], chosen: nil).place(at: 5, of: 10), 0)
  }

  func testOnlyAnotherLevelIsPicked() {
    let cases: [(Int, String?)] = [(-1, nil), (0, "low"), (1, nil), (3, "most"), (4, nil)]
    for (place, level) in cases {
      XCTAssertEqual(dial.level(at: place), level)
    }
    XCTAssertEqual(dial.level(steps: 1), "high")
    XCTAssertEqual(dial.level(steps: -1), "low")
    XCTAssertEqual(dial.filled(through: dial.place), 0.5)
    XCTAssertEqual(dial.filled(through: nil), 0)
  }
}
