import UIKit
import XCTest

@testable import Crowbar

final class CardSearchTests: XCTestCase {
  @MainActor
  func testBeforeItHasAnyRoomItsFieldStandsNowhereImpossible() {
    let search = CardSearch(say: { _ in })
    for width: CGFloat in [0, 10, 300] {
      search.frame = CGRect(x: 0, y: 0, width: width, height: 50)
      search.layoutIfNeeded()
      XCTAssertTrue(search.field.frame.origin.x.isFinite, "\(width)")
      XCTAssertEqual(search.field.frame.width, max(0, width - 34), "\(width)")
    }
  }

  @MainActor
  func testRustHearsWhatIsSoughtAndThatItIsNoLonger() {
    let rust = Rust()
    let search = CardSearch(say: rust.say)
    search.show("Search working threads", at: 3)
    XCTAssertEqual(search.field.font?.pointSize, 51)
    XCTAssertEqual(search.field.placeholder, "Search working threads")
    search.rest()
    XCTAssertEqual(rust.told, [])
    search.field.text = "tide"
    search.field.sendActions(for: .editingChanged)
    search.rest()
    XCTAssertEqual(rust.told, [.seekRunning(text: "tide"), .seekRunning(text: "")])
    XCTAssertEqual(search.field.text, "")
  }
}
