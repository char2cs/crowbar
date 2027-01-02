import UIKit
import XCTest

@testable import Crowbar

final class RunningTileViewTests: XCTestCase {
  @MainActor
  func testALetterStandsOnItsColorAndAnEmojiAlone() {
    let color = Tint(red: 1, green: 0, blue: 0, alpha: 1)
    let cases: [(RunningTile, String, UIColor?)] = [
      (.letter("H", color), "H", color.ink),
      (.emoji("🏹"), "🏹", nil),
    ]
    for (tile, text, ground) in cases {
      let view = RunningTileView(tile, colors: nil, symbols: SymbolShelf(.main))
      XCTAssertEqual(view.text, text)
      XCTAssertEqual(view.backgroundColor, ground)
    }
  }
}
