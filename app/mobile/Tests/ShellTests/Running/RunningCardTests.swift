import UIKit
import XCTest

@testable import Crowbar

final class RunningCardTests: XCTestCase {
  @MainActor
  func testItStandsAtTheBottomOnceRustSaysWhatRunsAndTakesOnlyItsOwnTouches() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let rust = Rust()
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: rust.say)
    XCTAssertTrue(card.isHidden)
    card.show(.idle)
    XCTAssertEqual(rust.told, [.runningStands(height: 84, raised: false)])
    XCTAssertFalse(card.isHidden)
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 706, width: 380, height: 84))
    XCTAssertEqual(card.controls.frame, CGRect(x: 17, y: 17, width: 346, height: 50))
    let cases: [(CGPoint, Bool)] = [
      (CGPoint(x: 200, y: 750), true), (CGPoint(x: 200, y: 300), false),
    ]
    for (point, isTaken) in cases {
      let touched = stage.view.hitTest(point, with: nil)
      XCTAssertEqual(touched !== stage.view, isTaken, "\(point)")
    }
    card.isHidden = true
    XCTAssertTrue(card.isHidden)
  }

  @MainActor
  func testItStandsHigherWithRowsAndClosesForAnotherComputer() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(try Contract.read("requests", "running"))
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 545, width: 380, height: 245))
    card.settle(to: .raised)
    card.show(.idle)
    XCTAssertEqual(card.rest, .raised)
    card.show(try Contract.read("requests", "running"))
    card.show(
      RunningContent(
        computer: "laptop",
        space: "home",
        rows: [],
        more: nil,
        spaces: [],
        empty: nil,
        search: "",
        newThread: "New thread",
        text: .usual
      )
    )
    XCTAssertEqual(card.rest, .closed)
  }

  @MainActor
  func testItFollowsTheTextSizeRustSendsAndItsButtonsStopWhereBarButtonsDo() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let usual: RunningContent = try Contract.read("requests", "running")
    card.show(usual)
    let plain = card.surface.frame.height
    card.show(usual.lettered(.huge))
    card.layoutIfNeeded()
    XCTAssertGreaterThan(card.surface.frame.height, plain)
    XCTAssertEqual(card.controls.frame.height, 50 * 23 / 17, accuracy: 0.5)
    XCTAssertEqual(card.search.frame.height, 50 * 3, accuracy: 0.5)
    XCTAssertLessThanOrEqual(card.controls.offer.frame.maxX, card.controls.bounds.width)
    XCTAssertGreaterThanOrEqual(
      card.controls.words.frame.width,
      card.controls.words.intrinsicContentSize.width - 0.5
    )
  }

  @MainActor
  func testItsGroundIsThePagesOwnWhereverTheCardStands() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    let place: RunningPlace = try Contract.read("requests", "placeRunning")
    card.move(place)
    for rest in [CardPull.Rest.closed, .raised] {
      card.settle(to: rest)
      let seen = card.surface.ground.convert(card.surface.ground.bounds, to: card)
      XCTAssertEqual(seen, place.page.rect, "\(rest)")
    }
    XCTAssertEqual(card.surface.ground.veil.backgroundColor, place.veil.ink)
    XCTAssertEqual(card.surface.ground.above.alpha, CGFloat(place.come), accuracy: 0.001)
  }

  @MainActor
  func testPulledUpItCoversThePageAndEscapeOrATapBesideItCloseIt() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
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
    let look: LookRequest = try Contract.read("requests", "look")
    card.show(.idle)
    card.settle(to: .raised)
    card.isHidden = true
    card.show(.idle)
    XCTAssertEqual(card.rest, .raised)
    card.follow(look.colors)
    XCTAssertEqual(card.surface.ground.backgroundColor, look.colors.surface.ink)
    XCTAssertEqual(card.controls.words.textColor, look.colors.onAccent.ink)
  }
}
