import UIKit
import XCTest

@testable import Crowbar

final class CardSearchTests: XCTestCase {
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
