import UIKit
import XCTest

@testable import Crowbar

final class CardSearchTests: XCTestCase {
  @MainActor
  func testBeforeItHasAnyRoomItsFieldStandsNowhereImpossible() {
    let search = CardSearch(symbols: SymbolShelf(.main), say: { _ in })
    let cases: [CGFloat] = [0, 10, 300]
    for width in cases {
      search.frame = CGRect(x: 0, y: 0, width: width, height: 50)
      search.layoutIfNeeded()
      XCTAssertTrue(search.field.frame.origin.x.isFinite, "\(width)")
      XCTAssertEqual(search.field.frame.width, max(0, width - 59), "\(width)")
    }
  }

  @MainActor
  func testItIsAFilledPillWithAMagnifierAndAPlaceholderThatIsRead() throws {
    let look: LookRequest = try Contract.read("requests", "look")
    let search = CardSearch(symbols: SymbolShelf(.main), say: { _ in })
    search.show("Search working threads", at: 1)
    search.follow(look.colors)
    search.frame = CGRect(x: 0, y: 0, width: 300, height: 50)
    search.layoutIfNeeded()
    XCTAssertEqual(search.backgroundColor, look.colors.raised.ink)
    XCTAssertEqual(search.layer.cornerRadius, 25)
    XCTAssertNotNil(search.glyph.image)
    XCTAssertLessThan(search.glyph.frame.maxX, search.field.frame.minX)
    let hint = try XCTUnwrap(search.field.attributedPlaceholder)
    let ink = hint.attribute(.foregroundColor, at: 0, effectiveRange: nil) as? UIColor
    XCTAssertEqual(ink, look.colors.quiet.ink)
  }

  @MainActor
  func testRustHearsWhatIsSoughtAndThatItIsNoLonger() {
    let rust = Rust()
    let search = CardSearch(symbols: SymbolShelf(.main), say: rust.say)
    search.show("Search working threads", at: 3)
    XCTAssertEqual(search.field.font?.pointSize, 23)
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
