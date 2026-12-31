import UIKit
import XCTest

@testable import Crowbar

final class KeyboardMoveTests: XCTestCase {
  private struct Case {
    let name: Notification.Name
    let top: CGFloat
    let height: Double
  }

  private let cases = [
    Case(name: UIResponder.keyboardWillChangeFrameNotification, top: 464, height: 336),
    Case(name: UIResponder.keyboardWillChangeFrameNotification, top: 900, height: 0),
    Case(name: UIResponder.keyboardWillHideNotification, top: 464, height: 0),
  ]

  @MainActor
  func testAKeyboardCoversTheAppFromItsUpperEdgeUntilItHides() {
    let window = UIWindow(frame: CGRect(x: 0, y: 0, width: 400, height: 800))
    let host = UIView(frame: window.bounds)
    window.addSubview(host)
    for item in cases {
      let frame = CGRect(x: 0, y: item.top, width: 400, height: 336)
      let note = Notification(
        name: item.name,
        userInfo: [
          UIResponder.keyboardFrameEndUserInfoKey: NSValue(cgRect: frame),
          UIResponder.keyboardAnimationDurationUserInfoKey: 0.4,
          UIResponder.keyboardAnimationCurveUserInfoKey: UInt(3),
        ]
      )
      let move = KeyboardMove(note, over: host)
      XCTAssertEqual(move?.height, item.height)
      XCTAssertEqual(move?.duration, 0.4)
      XCTAssertEqual(move?.curve, 3)
      XCTAssertEqual(move?.holder, item.height > 0 ? .sheet : .nobody)
    }
    XCTAssertNil(KeyboardMove(Notification(name: .init("other")), over: host))
  }
}
