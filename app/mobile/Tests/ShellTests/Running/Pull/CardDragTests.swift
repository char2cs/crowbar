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
    card.show(.idle)
    let pan = SlideTests.HeldPan(.began, speed: CGPoint(x: 0, y: -100))
    let drag = CardDrag(on: card, pan: pan)
    drag.drag()
    pan.held = .changed
    pan.moved = CGPoint(x: 0, y: -321)
    drag.drag()
    XCTAssertEqual(card.progress, 0.5, accuracy: 0.001)
    XCTAssertEqual(card.surface.frame.height, 411, accuracy: 0.5)
    pan.held = .ended
    drag.drag()
    card.track.finish()
    XCTAssertEqual(card.rest, .raised)
    XCTAssertEqual(card.surface.frame.height, 732, accuracy: 0.5)
  }

  @MainActor
  func testItStaysWhereTheFingerHasItThroughEveryLayout() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    let pan = SlideTests.HeldPan(.began, speed: CGPoint(x: 0, y: -10))
    let drag = CardDrag(on: card, pan: pan)
    drag.drag()
    pan.held = .changed
    pan.moved = CGPoint(x: 0, y: -200)
    drag.drag()
    let pulled = card.surface.frame.height
    for _ in 0..<2 {
      card.setNeedsLayout()
      card.layoutIfNeeded()
      XCTAssertEqual(card.surface.frame.height, pulled, accuracy: 0.5)
    }
    XCTAssertGreaterThan(pulled, 250)
  }

  @MainActor
  func testRowsThatComeWhileItIsHeldLeaveItsTopUnderTheFinger() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    let pan = SlideTests.HeldPan(.began, speed: CGPoint(x: 0, y: -10))
    let drag = card.listen(to: pan)
    drag.drag()
    pan.held = .changed
    pan.moved = CGPoint(x: 0, y: -100)
    drag.drag()
    let held = card.surface.frame
    let cases: [RunningContent] = [try Contract.read("requests", "running"), .idle]
    for content in cases {
      card.show(content)
      card.layoutIfNeeded()
      XCTAssertEqual(card.surface.frame.minY, held.minY, accuracy: 0.5)
      drag.drag()
      XCTAssertEqual(card.surface.frame.minY, held.minY, accuracy: 0.5)
    }
  }

  @MainActor
  func testLetGoItGoesOnFromTheFingerAndNeverBackToWhereItStarted() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    CATransaction.flush()
    let pan = SlideTests.HeldPan(.began, speed: CGPoint(x: 0, y: -10))
    let drag = card.listen(to: pan)
    drag.drag()
    pan.held = .changed
    pan.moved = CGPoint(x: 0, y: -300)
    drag.drag()
    CATransaction.flush()
    let held = card.surface.frame.height
    let heights = heights(of: card) {
      pan.held = .ended
      drag.drag()
    }
    XCTAssertFalse(heights.isEmpty)
    for height in heights {
      XCTAssertGreaterThanOrEqual(height, held - 1, "\(heights)")
      XCTAssertLessThanOrEqual(height, 732 + 1, "\(heights)")
    }
  }

  @MainActor
  private func heights(
    of card: RunningCard,
    after release: () -> Void
  ) -> [CGFloat] {
    var heights: [CGFloat] = []
    let arrived = expectation(description: "the card has arrived")
    arrived.assertForOverFulfill = false
    let step = card.track.step
    card.track.step = { value in
      step(value)
      heights.append(card.surface.frame.height)
      if !card.track.isMoving { arrived.fulfill() }
    }
    release()
    wait(for: [arrived], timeout: 3)
    return heights
  }

  @MainActor
  func testLetGoSlowlyItOpensPastAThirdAndClosesBelowMostOfTheWay() {
    let cases: [(CardPull.Rest, CGFloat, CardPull.Rest)] = [
      (.closed, -260, .raised), (.closed, -100, .closed),
      (.raised, 260, .closed), (.raised, 100, .raised),
    ]
    for (start, moved, end) in cases {
      XCTAssertEqual(letGo(from: start, after: moved), end, "\(start) \(moved)")
    }
  }

  @MainActor
  private func letGo(
    from start: CardPull.Rest,
    after moved: CGFloat
  ) -> CardPull.Rest {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    card.settle(to: start)
    card.track.finish()
    let pan = SlideTests.HeldPan(.began, speed: CGPoint(x: 0, y: moved < 0 ? -10 : 10))
    let drag = CardDrag(on: card, pan: pan)
    drag.drag()
    pan.held = .changed
    pan.moved = CGPoint(x: 0, y: moved)
    drag.drag()
    card.setNeedsLayout()
    card.layoutIfNeeded()
    pan.held = .ended
    drag.drag()
    return card.rest
  }
}
