import UIKit
import XCTest

@testable import Crowbar

final class FingersTests: XCTestCase {
  @MainActor
  func testAPanBeginsOnlyWhenRustSaysSo() {
    for (answer, begins) in [
      (#"{"kind":"swipe","begins":true}"#, true),
      (#"{"kind":"swipe","begins":false}"#, false),
      ("", false),
    ] {
      let host = UIView()
      let touch = FingerTouch(at: .zero, speed: .zero, in: host)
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
