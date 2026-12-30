import XCTest

@testable import Crowbar

final class DotStepTests: XCTestCase {
  private struct Case {
    let step: DotStep
    let start: CGPoint
    let end: CGPoint
  }

  func testAStepMovesADotAndStopsAtTheEdge() {
    let middle = CGPoint(x: 0.5, y: 0.5)
    let cases = [
      Case(step: .left, start: middle, end: CGPoint(x: 0.45, y: 0.5)),
      Case(step: .right, start: middle, end: CGPoint(x: 0.55, y: 0.5)),
      Case(step: .higher, start: middle, end: CGPoint(x: 0.5, y: 0.45)),
      Case(step: .lower, start: middle, end: CGPoint(x: 0.5, y: 0.55)),
      Case(step: .left, start: .zero, end: .zero),
    ]
    for item in cases {
      let place = item.step.place(from: Spot(item.start))
      XCTAssertEqual(place.across, item.end.x, accuracy: 1e-9)
      XCTAssertEqual(place.down, item.end.y, accuracy: 1e-9)
    }
  }
}
