import UIKit
import XCTest

@testable import Crowbar

final class KeyboardTests: XCTestCase {
  @MainActor
  func testAKeyboardThatStandsStillIsToldOnce() {
    let host = UIView(frame: CGRect(x: 0, y: 0, width: 400, height: 800))
    var told: [Message] = []
    let keyboard = Keyboard(under: host) { message in
      told.append(message)
      return Data()
    }
    let frame = NSValue(cgRect: CGRect(x: 0, y: 464, width: 400, height: 336))
    let note = Notification(
      name: UIResponder.keyboardWillChangeFrameNotification,
      userInfo: [UIResponder.keyboardFrameEndUserInfoKey: frame]
    )
    NotificationCenter.default.post(note)
    NotificationCenter.default.post(note)
    XCTAssertEqual(told, KeyboardMove(note, over: host).map { [.keyboard($0)] })
    XCTAssertTrue(host.gestureRecognizers?.contains(keyboard.pull) ?? false)
  }
}
