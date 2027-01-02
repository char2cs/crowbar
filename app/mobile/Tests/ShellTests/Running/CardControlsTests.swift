import UIKit
import XCTest

@testable import Crowbar

final class CardControlsTests: XCTestCase {
  private struct Stop {
    let progress: CGFloat
    let alpha: CGFloat
    let angle: CGFloat
  }

  private struct Way {
    let before: CGFloat
    let after: CGFloat
    let start: Double
    let length: Double
  }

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
    let cases = [
      Stop(progress: 0, alpha: 1, angle: .pi),
      Stop(progress: 0.2, alpha: 0.5, angle: .pi * 0.8),
      Stop(progress: 0.4, alpha: 0, angle: .pi * 0.6),
      Stop(progress: 1, alpha: 0, angle: 0),
    ]
    for stop in cases {
      let progress = stop.progress
      controls.turn(progress)
      controls.fade(from: progress, to: progress)
      XCTAssertEqual(controls.offer.alpha, stop.alpha, accuracy: 0.001, "\(progress)")
      let turned = CGAffineTransform(rotationAngle: stop.angle)
      XCTAssertEqual(controls.chevron.transform.a, turned.a, accuracy: 0.001, "\(progress)")
      XCTAssertEqual(controls.chevron.transform.b, turned.b, accuracy: 0.001, "\(progress)")
    }
  }

  @MainActor
  func testOnTheWayNewThreadIsGoneByTheTimeTheCardIsTwoFifthsUp() {
    let cases = [
      Way(before: 0, after: 1, start: 0, length: 0.4),
      Way(before: 1, after: 0, start: 0.6, length: 0.4),
      Way(before: 0.2, after: 1, start: 0, length: 0.25),
      Way(before: 0.7, after: 1, start: 0, length: 0),
    ]
    for way in cases {
      let span = CardControls.span(from: way.before, to: way.after)
      XCTAssertEqual(span.start, way.start, accuracy: 0.001, "\(way)")
      XCTAssertEqual(span.length, way.length, accuracy: 0.001, "\(way)")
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
