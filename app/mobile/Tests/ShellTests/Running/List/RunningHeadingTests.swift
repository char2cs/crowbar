import UIKit
import XCTest

@testable import Crowbar

final class RunningHeadingTests: XCTestCase {
  @MainActor
  func testItNamesItsSpaceBesideATileOfTwentyPoints() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let heading = RunningHeading(frame: CGRect(x: 0, y: 0, width: 380, height: 34))
    let style = RunningStyle(colors: nil, text: .usual)
    heading.show(content.spaces[0], in: style, symbols: SymbolShelf(.main))
    heading.layoutIfNeeded()
    XCTAssertEqual(heading.name.text, "Home")
    XCTAssertEqual(heading.accessibilityLabel, "Home")
    XCTAssertEqual(heading.tile?.frame.size, CGSize(width: 20, height: 20))
    XCTAssertEqual(heading.tile?.frame.minY, 7)
    XCTAssertEqual(heading.name.frame.minX, 49)
  }

  @MainActor
  func testWhatIsSeenOfItsTileBeginsOnTheRowsLine() throws {
    let color = Tint(red: 1, green: 0, blue: 0, alpha: 1)
    let cases: [RunningTile] = [
      .letter("H", color), .emoji("🏹"), .symbol("Check", .neutral),
    ]
    for tile in cases {
      let heading = RunningHeading(frame: CGRect(x: 0, y: 0, width: 380, height: 34))
      let space = RunningSpace(id: "home", name: "Home", tile: tile, rows: [])
      let style = RunningStyle(colors: nil, text: .usual)
      heading.show(space, in: style, symbols: SymbolShelf(.main))
      heading.layoutIfNeeded()
      let drawn = try XCTUnwrap(heading.tile)
      let seen = drawn.frame.minX + drawn.blank() * drawn.frame.width / drawn.bounds.width
      XCTAssertEqual(seen, 20, accuracy: 0.5, "\(tile)")
    }
  }
}

