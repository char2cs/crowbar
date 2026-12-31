import UIKit
import XCTest

@testable import Crowbar

final class KeyboardMotionTests: XCTestCase {
  func testTheMotionIsTheOneThatIosAnnounces() {
    let name = UIResponder.keyboardWillChangeFrameNotification
    let told: [AnyHashable: Any] = [
      UIResponder.keyboardAnimationDurationUserInfoKey: 0.4,
      UIResponder.keyboardAnimationCurveUserInfoKey: UInt(3),
    ]
    let full = KeyboardMotion(Notification(name: name, userInfo: told))
    XCTAssertEqual(full?.duration, 0.4)
    XCTAssertEqual(full?.curve, 3)
    let bare = KeyboardMotion(Notification(name: name, userInfo: [:]))
    XCTAssertEqual(bare?.duration, Motion.keyboardDuration)
    XCTAssertEqual(bare?.curve, Motion.keyboardCurve)
    XCTAssertNil(KeyboardMotion(Notification(name: name)))
  }
}
