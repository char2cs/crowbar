import CoreGraphics
import XCTest

@testable import Crowbar

final class CardPullTests: XCTestCase {
  private struct Stroke {
    let start: CardPull.Rest
    let speed: CGFloat
    let progress: CGFloat
    let rest: CardPull.Rest
  }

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
    let cases = [
      Stroke(start: .closed, speed: -400, progress: 0.05, rest: .raised),
      Stroke(start: .closed, speed: -100, progress: 0.31, rest: .raised),
      Stroke(start: .closed, speed: -100, progress: 0.29, rest: .closed),
      Stroke(start: .raised, speed: 100, progress: 0.71, rest: .raised),
      Stroke(start: .raised, speed: 100, progress: 0.69, rest: .closed),
      Stroke(start: .raised, speed: 400, progress: 0.95, rest: .closed),
    ]
    for stroke in cases {
      let start = stroke.start
      let pull = CardPull(start: start, caught: start.rawValue, travel: Self.travel)
      let rest = pull.rest(speed: stroke.speed, at: stroke.progress)
      XCTAssertEqual(rest, stroke.rest, "\(stroke)")
    }
  }

  func testTheFingersSpeedGoesIntoTheSpring() {
    let pull = CardPull(start: .closed, caught: 0, travel: Self.travel)
    XCTAssertEqual(pull.push(speed: -600, from: 0.5, to: .raised), 2, accuracy: 0.0001)
    XCTAssertEqual(pull.push(speed: 300, from: 0.5, to: .closed), 1, accuracy: 0.0001)
    XCTAssertEqual(pull.push(speed: -600, from: 1, to: .raised), 0)
  }
}
