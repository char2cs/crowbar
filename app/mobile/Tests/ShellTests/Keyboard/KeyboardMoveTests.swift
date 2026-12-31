import UIKit
import XCTest

@testable import Crowbar

final class KeyboardMoveTests: XCTestCase {
  @MainActor
  func testAKeyboardThatCoversNothingBelongsToNobody() throws {
    let note = Notification(name: UIResponder.keyboardWillHideNotification, userInfo: [:])
    let motion = try XCTUnwrap(KeyboardMotion(note))
    let cases: [(Double, KeyboardHolder)] = [(336, .sheet), (0, .nobody)]
    for (height, holder) in cases {
      let move = KeyboardMove(motion, to: height, over: UIView())
      XCTAssertEqual(move.height, height)
      XCTAssertEqual(move.duration, motion.duration)
      XCTAssertEqual(move.curve, motion.curve)
      XCTAssertEqual(move.holder, holder)
    }
  }
}
