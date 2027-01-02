import UIKit
import XCTest

@testable import Crowbar

final class KeyboardTests: XCTestCase {
  private struct Case {
    let keys: [ActionButton]?
    let frame: CGRect
    let covered: CGFloat
    let isTouched: Bool
  }

  private struct Pull {
    let covered: CGFloat
    let state: UIGestureRecognizer.State
    let speed: CGPoint
    let isSaid: Bool
  }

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
  func testTheRowTakesTouchesOnlyWithKeysOverADockedKeyboard() throws {
    let stage = Stage.lit()
    let hand = HandGuide(in: stage.view)
    let keyboard = Keyboard(under: stage.view, from: hand.guide, say: { _ in })
    let row = try XCTUnwrap(stage.view.subviews.lazy.compactMap { $0 as? KeyRow }.first)
    row.frame = CGRect(x: 0, y: 412, width: 400, height: 52)
    let request: KeyRowRequest = try Contract.read("requests", "keys")
    let cases = [
      Case(keys: nil, frame: Self.docked, covered: 336, isTouched: false),
      Case(keys: request.items, frame: Self.docked, covered: 336, isTouched: true),
      Case(keys: nil, frame: Self.floating, covered: 0, isTouched: false),
      Case(keys: nil, frame: Self.docked, covered: 336, isTouched: true),
      Case(keys: [], frame: Self.docked, covered: 336, isTouched: false),
      Case(keys: request.items, frame: Self.docked, covered: 336, isTouched: true),
      Case(keys: nil, frame: .zero, covered: 0, isTouched: false),
    ]
    for item in cases {
      item.keys.map(keyboard.show)
      announce(item.frame)
      hand.cover(item.covered)
      XCTAssertEqual(row.hitTest(CGPoint(x: 200, y: 26), with: nil) != nil, item.isTouched)
    }
  }

  @MainActor
  func testThePullOnlyWatchesSoThePageHearsAFingerEndAtOnce() {
    let stage = Stage.lit()
    let hand = HandGuide(in: stage.view)
    let keyboard = Keyboard(under: stage.view, from: hand.guide, say: { _ in })
    XCTAssertFalse(keyboard.pull.cancelsTouchesInView, "the page hears it too")
    XCTAssertFalse(keyboard.pull.delaysTouchesEnded, "and as soon")
  }

  @MainActor
  func testOnlyAPullThatPutsTheKeyboardAwayIsSaid() {
    let stage = Stage.lit()
    let (rust, hand) = (Rust(), HandGuide(in: stage.view))
    let keyboard = Keyboard(under: stage.view, from: hand.guide, say: rust.say)
    let (down, across) = (CGPoint(x: 40, y: 600), CGPoint(x: 600, y: 40))
    let cases = [
      Pull(covered: 336, state: .began, speed: across, isSaid: false),
      Pull(covered: 336, state: .changed, speed: down, isSaid: false),
      Pull(covered: 336, state: .began, speed: down, isSaid: true),
      Pull(covered: 0, state: .began, speed: down, isSaid: false),
    ]
    for pull in cases {
      announce(Self.docked)
      hand.cover(pull.covered)
      let before = rust.told.count
      keyboard.pulled(SlideTests.HeldPan(pull.state, speed: pull.speed))
      XCTAssertEqual(Array(rust.told.dropFirst(before)), pull.isSaid ? [.keyboardPutAway] : [])
    }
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
