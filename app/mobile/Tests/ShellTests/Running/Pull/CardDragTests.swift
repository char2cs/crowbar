import UIKit
import XCTest

@testable import Crowbar

final class CardDragTests: XCTestCase {
  @MainActor
  func testOnlyAStrokeUpOrDownMovesTheCardAndThePageBelowWaitsForIt() {
    let stage = Stage.lit()
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let cases: [(CGPoint, Bool)] = [
      (CGPoint(x: 10, y: -200), true),
      (CGPoint(x: 5, y: 200), true),
      (CGPoint(x: 300, y: -20), false),
    ]
    for (speed, begins) in cases {
      let pan = SlideTests.HeldPan(.possible, speed: speed)
      let drag = CardDrag(on: card, pan: pan)
      XCTAssertEqual(drag.gestureRecognizerShouldBegin(pan), begins, "\(speed)")
    }
    let below = UIPanGestureRecognizer()
    stage.view.addGestureRecognizer(below)
    let drag = CardDrag(on: card)
    XCTAssertTrue(drag.gestureRecognizer(drag.pan, shouldBeRequiredToFailBy: below))
    let tap = UITapGestureRecognizer()
    XCTAssertFalse(drag.gestureRecognizer(drag.pan, shouldBeRequiredToFailBy: tap))
  }

  @MainActor
  func testTheCardFollowsTheFingerAndComesToRestWhenItLeaves() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let asked: NewThreadRequest = try Contract.read("requests", "newThread")
    card.show(asked)
    let pan = SlideTests.HeldPan(.began, speed: CGPoint(x: 0, y: -100))
    let drag = CardDrag(on: card, pan: pan)
    drag.drag()
    pan.held = .changed
    pan.moved = CGPoint(x: 0, y: -324)
    drag.drag()
    XCTAssertEqual(card.progress, 0.5, accuracy: 0.001)
    XCTAssertEqual(card.surface.frame.height, 408, accuracy: 0.5)
    pan.held = .ended
    drag.drag()
    XCTAssertEqual(card.rest, .raised)
    XCTAssertEqual(card.surface.frame.height, 732, accuracy: 0.5)
  }
}
