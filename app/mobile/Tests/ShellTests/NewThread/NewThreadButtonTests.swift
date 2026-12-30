import UIKit
import XCTest

@testable import Crowbar

final class NewThreadButtonTests: XCTestCase {
  @MainActor
  func testTheButtonStandsWhereRustSaysAndShowsItsWordsWhenItIsWide() throws {
    let stage = Stage.lit()
    let rust = Rust()
    let made = NewThreadButton(in: stage.view, symbols: SymbolShelf(.main), say: rust.say)
    XCTAssertTrue(made.button.isHidden)
    let cases: [(CGRect, String?)] = [
      (CGRect(x: 328, y: 780, width: 50, height: 50), nil),
      (CGRect(x: 200, y: 780, width: 160, height: 50), "New thread"),
    ]
    for (rect, title) in cases {
      let frame = Frame(left: rect.minX, top: rect.minY, width: rect.width, height: rect.height)
      made.show(NewThreadRequest(title: "New thread", frame: frame))
      XCTAssertEqual(made.button.frame, rect)
      XCTAssertEqual(made.button.configuration?.title, title)
      XCTAssertEqual(made.button.accessibilityLabel, "New thread")
      XCTAssertFalse(made.button.isHidden)
    }
    made.button.sendActions(for: .primaryActionTriggered)
    XCTAssertEqual(rust.told, [.newThread])
    made.hide()
    XCTAssertTrue(made.button.isHidden)
  }
}
