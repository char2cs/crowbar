import CoreGraphics
import XCTest

@testable import Crowbar

final class CardPullTests: XCTestCase {
  private static let travel: CGFloat = 600

  func testTheCardFollowsTheFingerAndGivesLittlePastItsEnds() {
    let pull = CardPull(start: .closed, caught: 0, travel: Self.travel)
    let cases: [(CGFloat, CGFloat)] = [
      (-300, 0.5),
      (100, -100 / 600 * 0.08),
      (-900, 1 + 0.5 * 0.08),
    ]
    for (moved, progress) in cases {
      XCTAssertEqual(pull.progress(moved: moved), progress, accuracy: 0.0001, "\(moved)")
    }
  }

  func testAQuickStrokeGoesItsWayAndASlowOneByHowFarItCame() {
    let cases: [(CardPull.Rest, CGFloat, CGFloat, CardPull.Rest)] = [
      (.closed, -400, 0.05, .raised),
      (.closed, -100, 0.31, .raised),
      (.closed, -100, 0.29, .closed),
      (.raised, 100, 0.71, .raised),
      (.raised, 100, 0.69, .closed),
      (.raised, 400, 0.95, .closed),
    ]
    for (start, speed, progress, rest) in cases {
      let pull = CardPull(start: start, caught: start.rawValue, travel: Self.travel)
      XCTAssertEqual(pull.rest(speed: speed, at: progress), rest, "\(start) \(speed) \(progress)")
    }
  }

  func testTheFingersSpeedGoesIntoTheSpring() {
    let pull = CardPull(start: .closed, caught: 0, travel: Self.travel)
    XCTAssertEqual(pull.push(speed: -600, from: 0.5, to: .raised), 2, accuracy: 0.0001)
    XCTAssertEqual(pull.push(speed: 300, from: 0.5, to: .closed), 1, accuracy: 0.0001)
    XCTAssertEqual(pull.push(speed: -600, from: 1, to: .raised), 0)
  }
}
