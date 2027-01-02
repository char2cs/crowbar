import UIKit
import XCTest

@testable import Crowbar

final class StatusBarTests: XCTestCase {
  private struct Case {
    let name: String
    var stands = CardPull.Rest.raised
    var hides = false
    var scrolled: CGFloat = 0
    var ends = CardPull.Rest.raised
    var told: [Message] = []
  }

  @MainActor
  func testATapOnTheStatusBarIsToldAndScrollsNothingItself() {
    let stage = Stage.lit()
    let rust = Rust()
    let bar = StatusBar(over: stage.view, card: card(over: stage.view), say: rust.say)
    stage.window.layoutIfNeeded()
    XCTAssertTrue(bar.scrollsToTop)
    XCTAssertGreaterThan(bar.contentOffset.y, 0)
    XCTAssertEqual(bar.frame.size, CGSize(width: stage.view.bounds.width, height: 0))
    XCTAssertEqual(bar.delegate?.scrollViewShouldScrollToTop?(bar), false)
    XCTAssertEqual(rust.told, [.scrollToTop])
  }

  @MainActor
  func testItLeavesTheTapToWhatCoversTheApp() {
    let root = HandController()
    let bar = StatusBar(over: root.view, card: card(over: root.view), say: Rust().say)
    let covers = Covers(over: root, moves: HandController.moves)
    covers.uncovered = { bar.scrollsToTop = $0 }
    let controller = HandController()
    let cover = covers.put(controller) {}
    root.arrive()
    XCTAssertFalse(bar.scrollsToTop)
    covers.take(cover)
    root.arrive()
    XCTAssertTrue(bar.scrollsToTop)
  }
  @MainActor
  func testTheRaisedCardTakesTheTapAndTheTreeBeneathStays() {
    let cases = [
      Case(name: "its list goes to its top first", scrolled: 40),
      Case(name: "at its top it closes", ends: .closed),
      Case(name: "closed it leaves the tap", stands: .closed, ends: .closed, told: [.scrollToTop]),
      Case(name: "away it leaves the tap", hides: true, scrolled: 40, told: [.scrollToTop]),
    ]
    for item in cases {
      let (stage, rust) = (Stage.lit(), Rust())
      let card = card(over: stage.view)
      card.settle(to: item.stands)
      card.track.finish()
      card.list.contentOffset.y = item.scrolled
      card.isHidden = item.hides
      let bar = StatusBar(over: stage.view, card: card, say: rust.say)
      XCTAssertEqual(bar.delegate?.scrollViewShouldScrollToTop?(bar), false)
      XCTAssertEqual(card.rest, item.ends, item.name)
      XCTAssertEqual(card.list.contentOffset.y, item.hides ? item.scrolled : 0, item.name)
      XCTAssertEqual(rust.told, item.told, item.name)
    }
  }

  @MainActor
  private func card(over view: UIView) -> RunningCard {
    let card = RunningCard(over: view, symbols: SymbolShelf(.main), say: { _ in })
    card.list.motion = { .fade }
    card.show(.idle)
    return card
  }
}
