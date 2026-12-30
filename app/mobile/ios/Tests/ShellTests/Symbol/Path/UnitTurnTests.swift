import CoreGraphics
import XCTest

@testable import Crowbar

final class UnitTurnTests: XCTestCase {
  private struct Case {
    let arc: UnitTurn.Arc
    let way: UnitTurn.Way
    let sweep: Double
  }

  func testTheWayAndTheLengthOfATurnAreThoseAskedFor() {
    let quarter = Double.pi / 2
    let cases = [
      Case(arc: .small, way: .forth, sweep: quarter),
      Case(arc: .small, way: .back, sweep: -quarter),
      Case(arc: .large, way: .forth, sweep: 3 * quarter),
      Case(arc: .large, way: .back, sweep: -3 * quarter),
    ]
    for item in cases {
      let end = CGPoint(x: 0, y: 1)
      let turn = UnitTurn(from: CGPoint(x: 1, y: 0), to: end, arc: item.arc, way: item.way)
      let last = turn.point(at: turn.start + turn.sweep, pulled: 0)
      XCTAssertEqual(turn.sweep, item.sweep, accuracy: 1e-9)
      XCTAssertEqual(last.x, end.x, accuracy: 1e-9)
      XCTAssertEqual(last.y, end.y, accuracy: 1e-9)
    }
  }
}
