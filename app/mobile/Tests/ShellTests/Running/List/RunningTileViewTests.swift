import UIKit
import XCTest

@testable import Crowbar

final class RunningTileViewTests: XCTestCase {
  private struct Case {
    let tile: RunningTile
    let text: String
    let ground: UIColor?
  }

  @MainActor
  func testALetterStandsOnItsColorAndAnEmojiAlone() {
    let color = Tint(red: 1, green: 0, blue: 0, alpha: 1)
    let cases = [
      Case(tile: .letter("H", color), text: "H", ground: color.ink),
      Case(tile: .emoji("🏹"), text: "🏹", ground: .clear),
    ]
    for item in cases {
      let view = RunningTileView(item.tile, colors: nil, symbols: SymbolShelf(.main))
      XCTAssertEqual(view.text, item.text)
      XCTAssertEqual(view.backgroundColor, item.ground)
    }
  }
}
