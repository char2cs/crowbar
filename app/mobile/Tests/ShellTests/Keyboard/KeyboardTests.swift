import UIKit
import XCTest

@testable import Crowbar

final class KeyboardTests: XCTestCase {
  private static let floating = CGRect(x: 60, y: 400, width: 320, height: 260)
  private static let docked = CGRect(x: 0, y: 464, width: 400, height: 336)

  @MainActor
  func testOnlyWhatADockedKeyboardCoversIsTold() {
    let stage = Stage.lit()
    let (rust, hand) = (Rust(), HandGuide(in: stage.view))
    let keyboard = Keyboard(under: stage.view, from: hand.guide, say: rust.say)
    let cases: [(CGRect, CGFloat)] = [
      (Self.docked, 336), (Self.floating, 0), (Self.docked, 336), (.zero, 0),
    ]
    for (frame, covered) in cases {
      announce(frame)
      hand.cover(covered)
      XCTAssertEqual(heights(rust).last, covered)
    }
    XCTAssertTrue(stage.view.gestureRecognizers?.contains(keyboard.pull) ?? false)
  }

  @MainActor
  func testAKeyboardThatStandsStillIsToldOnceAndItsRowAddsToIt() throws {
    let stage = Stage.lit()
    let (rust, hand) = (Rust(), HandGuide(in: stage.view))
    let keyboard = Keyboard(under: stage.view, from: hand.guide, say: rust.say)
    let request: KeyRowRequest = try Contract.read("requests", "keys")
    keyboard.show(request.items)
    XCTAssertEqual(rust.told, [])
    keyboard.show([])
    hand.cover(Self.docked.height)
    announce(Self.docked)
    hand.settle()
    announce(Self.docked)
    hand.settle()
    XCTAssertEqual(heights(rust), [Self.docked.height])
    keyboard.show(request.items)
    keyboard.show(request.items)
    XCTAssertEqual(rust.told.count, 2)
    XCTAssertGreaterThan(try XCTUnwrap(heights(rust).last), Self.docked.height)
    keyboard.show([])
    XCTAssertEqual(heights(rust).last, Self.docked.height)
  }

  @MainActor
  private func announce(_ frame: CGRect) {
    NotificationCenter.default.post(
      name: UIResponder.keyboardWillChangeFrameNotification,
      object: nil,
      userInfo: [UIResponder.keyboardFrameEndUserInfoKey: NSValue(cgRect: frame)]
    )
  }

  @MainActor
  private func heights(_ rust: Rust) -> [CGFloat] {
    rust.told.compactMap { message in
      guard case .keyboard(let move) = message else { return nil }
      return move.height
    }
  }
}
