import UIKit
import XCTest

@testable import Crowbar

final class StatusBarTests: XCTestCase {
  @MainActor
  func testATapOnTheStatusBarIsToldAndScrollsNothingItself() {
    let stage = Stage.lit()
    let rust = Rust()
    let bar = StatusBar(over: stage.view, say: rust.say)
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
    let bar = StatusBar(over: root.view, say: Rust().say)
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
}
