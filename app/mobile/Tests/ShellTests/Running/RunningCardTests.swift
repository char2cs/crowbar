import UIKit
import XCTest

@testable import Crowbar

final class RunningCardTests: XCTestCase {
  @MainActor
  func testItStandsAtTheBottomOnceRustAsksForNewThreadAndTakesOnlyItsOwnTouches() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    XCTAssertTrue(card.isHidden)
    let asked: NewThreadRequest = try Contract.read("requests", "newThread")
    card.show(asked)
    XCTAssertFalse(card.isHidden)
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 706, width: 380, height: 84))
    XCTAssertEqual(card.controls.frame, CGRect(x: 17, y: 17, width: 346, height: 50))
    let cases: [(CGPoint, Bool)] = [(CGPoint(x: 200, y: 750), true), (CGPoint(x: 200, y: 300), false)]
    for (point, isTaken) in cases {
      let touched = stage.view.hitTest(point, with: nil)
      XCTAssertEqual(touched !== stage.view, isTaken, "\(point)")
    }
    card.isHidden = true
    XCTAssertTrue(card.isHidden)
  }

  @MainActor
  func testPulledUpItCoversThePageAndEscapeOrATapBesideItCloseIt() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let asked: NewThreadRequest = try Contract.read("requests", "newThread")
    card.show(asked)
    XCTAssertFalse(card.accessibilityPerformEscape())
    card.controls.chevron.sendActions(for: .primaryActionTriggered)
    XCTAssertEqual(card.rest, .raised)
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 58, width: 380, height: 732))
    XCTAssertTrue(card.accessibilityViewIsModal)
    XCTAssertEqual(card.controls.chevron.accessibilityLabel, "Show less")
    XCTAssertTrue(card.dim.isUserInteractionEnabled)
    XCTAssertFalse(stage.view.hitTest(CGPoint(x: 200, y: 20), with: nil) === stage.view)
    card.dim.sendActions(for: .touchUpInside)
    XCTAssertEqual(card.rest, .closed)
    XCTAssertFalse(card.accessibilityViewIsModal)
    XCTAssertEqual(card.controls.chevron.accessibilityLabel, "Show every working thread")
    card.controls.chevron.sendActions(for: .primaryActionTriggered)
    XCTAssertTrue(card.accessibilityPerformEscape())
    XCTAssertEqual(card.rest, .closed)
  }

  @MainActor
  func testItStaysUpWhileItIsAwayAndWearsTheLook() throws {
    let stage = Stage.lit()
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let request: NewThreadRequest = try Contract.read("requests", "newThread")
    let look: LookRequest = try Contract.read("requests", "look")
    card.show(request)
    card.settle(to: .raised)
    card.isHidden = true
    card.show(request)
    XCTAssertEqual(card.rest, .raised)
    card.follow(look.colors)
    XCTAssertEqual(card.surface.ground.backgroundColor, look.colors.surface.ink)
    XCTAssertEqual(
      card.controls.start.configuration?.baseForegroundColor,
      look.colors.onAccent.ink
    )
  }
}
