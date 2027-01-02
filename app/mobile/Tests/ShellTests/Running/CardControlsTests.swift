import UIKit
import XCTest

@testable import Crowbar

final class CardControlsTests: XCTestCase {
  @MainActor
  func testTheChevronStandsLeftAndNewThreadRightAndSaysThatItWasPressed() {
    let stage = Stage.lit()
    let rust = Rust()
    let controls = CardControls(symbols: SymbolShelf(.main), say: rust.say)
    stage.view.addSubview(controls)
    controls.show("New thread", at: 1)
    controls.frame = CGRect(x: 0, y: 0, width: 346, height: 50)
    controls.layoutIfNeeded()
    XCTAssertEqual(controls.chevron.center, CGPoint(x: 25, y: 25))
    XCTAssertEqual(controls.offer.frame.maxX, 346, accuracy: 0.5)
    XCTAssertEqual(controls.start.frame, controls.offer.bounds)
    XCTAssertEqual(controls.plus.frame, CGRect(x: 26, y: 17, width: 16, height: 16))
    XCTAssertEqual(controls.words.frame.minX, 48)
    XCTAssertEqual(controls.words.text, "New thread")
    XCTAssertEqual(controls.start.accessibilityIdentifier, "new-thread")
    controls.start.sendActions(for: .primaryActionTriggered)
    XCTAssertEqual(rust.told, [.newThread])
  }

  @MainActor
  func testItsWordsAndPlusTakeTheColorInFullAndStandOnNoGlass() {
    let controls = CardControls(symbols: SymbolShelf(.main), say: { _ in })
    let ink = UIColor(red: 1, green: 1, blue: 1, alpha: 1)
    controls.follow(ink)
    XCTAssertEqual(controls.words.textColor, ink)
    XCTAssertEqual(controls.plus.tintColor, ink)
    for view: UIView in [controls.words, controls.plus] {
      let above = sequence(first: view) { $0.superview }
      XCTAssertFalse(above.contains { $0 is UIVisualEffectView || $0 is UIButton })
      XCTAssertEqual(view.alpha, 1)
    }
  }

  @MainActor
  func testNewThreadFadesEarlyAndTheChevronTurnsOverTheWholeWay() {
    let controls = CardControls(symbols: SymbolShelf(.main), say: { _ in })
    let cases: [(CGFloat, CGFloat, CGFloat)] = [
      (0, 1, .pi),
      (0.2, 0.5, .pi * 0.8),
      (0.4, 0, .pi * 0.6),
      (1, 0, 0),
    ]
    for (progress, alpha, angle) in cases {
      controls.turn(progress)
      controls.fade(from: progress, to: progress)
      XCTAssertEqual(controls.offer.alpha, alpha, accuracy: 0.001, "\(progress)")
      let turned = CGAffineTransform(rotationAngle: angle)
      XCTAssertEqual(controls.chevron.transform.a, turned.a, accuracy: 0.001, "\(progress)")
      XCTAssertEqual(controls.chevron.transform.b, turned.b, accuracy: 0.001, "\(progress)")
    }
  }

  @MainActor
  func testOnTheWayNewThreadIsGoneByTheTimeTheCardIsTwoFifthsUp() {
    let cases: [(CGFloat, CGFloat, Double, Double)] = [
      (0, 1, 0, 0.4),
      (1, 0, 0.6, 0.4),
      (0.2, 1, 0, 0.25),
      (0.7, 1, 0, 0),
    ]
    for (from, to, start, length) in cases {
      let span = CardControls.span(from: from, to: to)
      XCTAssertEqual(span.start, start, accuracy: 0.001, "\(from) \(to)")
      XCTAssertEqual(span.length, length, accuracy: 0.001, "\(from) \(to)")
    }
  }

  @MainActor
  func testItsHeightAndWordsFollowTheTextAsFarAsBarButtonsDo() {
    let cases: [(CGFloat, CGFloat)] = [(0.8, 50), (1, 50), (1.2, 60), (3, 50 * 23 / 17)]
    for (scale, height) in cases {
      XCTAssertEqual(CardControls.height(at: scale), height, accuracy: 0.001, "\(scale)")
    }
    let controls = CardControls(symbols: SymbolShelf(.main), say: { _ in })
    controls.show("New thread", at: 3)
    XCTAssertEqual(controls.words.font.pointSize, 15 * 23 / 17, accuracy: 0.001)
  }
}
