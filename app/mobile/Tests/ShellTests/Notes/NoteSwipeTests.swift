import XCTest

@testable import Crowbar

final class NoteSwipeTests: XCTestCase {
  private struct Case {
    let travelled: CGPoint
    let speed: CGPoint
    let takesAway: Bool
    let exit: CGPoint
  }

  func testFarOrFastTakesANoteAwayUnlessTheFingerTurnsBack() {
    let still = CGPoint.zero
    let cases = [
      Case(travelled: CGPoint(x: 20, y: 0), speed: still, takesAway: false, exit: right),
      Case(travelled: CGPoint(x: 80, y: 0), speed: still, takesAway: true, exit: right),
      Case(travelled: CGPoint(x: -80, y: 9), speed: still, takesAway: true, exit: left),
      Case(
        travelled: CGPoint(x: 20, y: 0),
        speed: CGPoint(x: 900, y: 0),
        takesAway: true,
        exit: right
      ),
      Case(
        travelled: CGPoint(x: 80, y: 0),
        speed: CGPoint(x: -900, y: 0),
        takesAway: false,
        exit: right
      ),
      Case(travelled: CGPoint(x: 5, y: 80), speed: still, takesAway: true, exit: down),
      Case(travelled: CGPoint(x: 0, y: -80), speed: still, takesAway: false, exit: right),
    ]
    for item in cases {
      let swipe = NoteSwipe(travelled: item.travelled, speed: item.speed)
      XCTAssertEqual(swipe.takesAway, item.takesAway, "\(item.travelled)")
      XCTAssertEqual(swipe.exit(past: CGSize(width: 400, height: 800)), item.exit)
    }
  }

  private let right = CGPoint(x: 400, y: 0)
  private let left = CGPoint(x: -400, y: 0)
  private let down = CGPoint(x: 0, y: 800)
}
