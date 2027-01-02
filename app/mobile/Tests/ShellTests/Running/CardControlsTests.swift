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
    controls.show("New thread")
    controls.frame = CGRect(x: 0, y: 0, width: 346, height: 50)
    controls.layoutIfNeeded()
    XCTAssertEqual(controls.chevron.center, CGPoint(x: 25, y: 25))
    XCTAssertEqual(controls.start.frame.maxX, 346, accuracy: 0.5)
    XCTAssertEqual(controls.start.frame.height, 50)
    XCTAssertEqual(controls.start.configuration?.title, "New thread")
    XCTAssertEqual(controls.start.accessibilityIdentifier, "new-thread")
    controls.start.sendActions(for: .primaryActionTriggered)
    XCTAssertEqual(rust.told, [.newThread])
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
      XCTAssertEqual(controls.start.alpha, alpha, accuracy: 0.001, "\(progress)")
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
  func testItsHeightFollowsTheTextAsFarAsTheGlassWordsDo() {
    let heights = [UIContentSizeCategory.small, .large, .extraExtraExtraLarge, .accessibilityLarge]
      .map { CardControls.height(for: UITraitCollection(preferredContentSizeCategory: $0)) }
    XCTAssertEqual(heights[0], 50)
    XCTAssertEqual(heights[1], 50)
    XCTAssertGreaterThan(heights[2], 50)
    XCTAssertEqual(heights[3], heights[2])
  }
}
