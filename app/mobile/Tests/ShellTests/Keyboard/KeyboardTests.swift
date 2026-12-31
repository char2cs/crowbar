import UIKit
import XCTest

@testable import Crowbar

final class KeyboardTests: XCTestCase {
  @MainActor
  func testAKeyboardThatStandsStillIsToldOnceAndItsRowAddsToIt() throws {
    let stage = Stage.lit()
    let rust = Rust()
    let keyboard = Keyboard(under: stage.view, say: rust.say)
    let request: KeyRowRequest = try Contract.read("requests", "keys")
    let frame = NSValue(cgRect: CGRect(x: 0, y: 464, width: 400, height: 336))
    let note = Notification(
      name: UIResponder.keyboardWillChangeFrameNotification,
      userInfo: [UIResponder.keyboardFrameEndUserInfoKey: frame]
    )
    let move = try XCTUnwrap(KeyboardMove(note, over: stage.view))
    NotificationCenter.default.post(note)
    NotificationCenter.default.post(note)
    XCTAssertEqual(rust.told, [.keyboard(move)])
    keyboard.show(request.items)
    keyboard.show(request.items)
    XCTAssertEqual(rust.told.count, 2)
    XCTAssertNotEqual(rust.told.last, .keyboard(move))
    keyboard.show([])
    XCTAssertEqual(rust.told.last, .keyboard(move))
    XCTAssertTrue(stage.view.gestureRecognizers?.contains(keyboard.pull) ?? false)
  }
}
