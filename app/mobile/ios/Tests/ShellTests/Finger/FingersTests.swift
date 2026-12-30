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
      let fingers = Fingers(on: host) { $0 == .findSwipe(touch) ? Data(answer.utf8) : Data() }
      XCTAssertEqual(fingers.gestureRecognizerShouldBegin(fingers.pan), begins)
    }
  }

  @MainActor
  func testScrollersWaitForThePan() {
    let fingers = Fingers(on: UIView()) { _ in Data() }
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
