import UIKit
import XCTest

@testable import Crowbar

final class FingersTests: XCTestCase {
  private struct Case {
    let moved: CGPoint
    let speed: CGPoint
  }

  private final class Landing: UITouch {
    private let place: CGPoint

    init(at place: CGPoint) {
      self.place = place
      super.init()
    }

    override func location(in view: UIView?) -> CGPoint { place }
  }

  @MainActor
  func testRustHearsWhereTheFingerLandedAndWhereItGoes() {
    let cases = [
      Case(moved: .zero, speed: .zero),
      Case(moved: .zero, speed: CGPoint(x: 900, y: 90)),
      Case(moved: CGPoint(x: 4, y: 1), speed: CGPoint(x: 900, y: 90)),
    ]
    for item in cases {
      let (host, rust) = (UIView(), Rust())
      let fingers = Fingers(on: host, answers: Answers(ask: rust.ask), tell: rust.say)
      let landed = CGPoint(x: 2, y: 400)
      let pan = SlideTests.HeldPan(
        .possible,
        at: CGPoint(x: 12, y: 401),
        moved: item.moved,
        speed: item.speed
      )
      XCTAssertTrue(fingers.gestureRecognizer(pan, shouldReceive: Landing(at: landed)))
      pan.touches = 1
      _ = fingers.gestureRecognizer(pan, shouldReceive: Landing(at: CGPoint(x: 300, y: 9)))
      _ = fingers.gestureRecognizerShouldBegin(pan)
      let touch = FingerTouch(at: landed, movement: CGPoint(x: 10, y: 1), in: host)
      XCTAssertEqual(rust.told, [.findSwipe(touch)])
    }
  }

  @MainActor
  func testAPanBeginsOnlyWhenRustSaysSo() {
    for (answer, begins) in [
      (#"{"kind":"swipe","begins":true}"#, true),
      (#"{"kind":"swipe","begins":false}"#, false),
      ("", false),
    ] {
      let host = UIView()
      let touch = FingerTouch(at: .zero, movement: .zero, in: host)
      let fingers = Fingers(
        on: host,
        answers: Answers(ask: { $0 == .findSwipe(touch) ? Data(answer.utf8) : Data() }),
        tell: { XCTFail("\($0) is no question") }
      )
      XCTAssertEqual(fingers.gestureRecognizerShouldBegin(fingers.pan), begins)
    }
  }

  @MainActor
  func testScrollersWaitForThePan() {
    let fingers = Fingers(on: UIView(), answers: Answers(ask: { _ in Data() }), tell: { _ in })
    let scroller = UIScrollView()
    let elsewhere = UIPanGestureRecognizer()
    UIView().addGestureRecognizer(elsewhere)
    XCTAssertTrue(
      fingers.gestureRecognizer(
        fingers.pan,
        shouldBeRequiredToFailBy: scroller.panGestureRecognizer
      )
    )
    XCTAssertFalse(
      fingers.gestureRecognizer(fingers.pan, shouldBeRequiredToFailBy: elsewhere)
    )
  }
}
