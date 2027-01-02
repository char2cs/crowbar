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
    XCTAssertEqual(heading.tile?.frame, CGRect(x: 20, y: 7, width: 20, height: 20))
    XCTAssertEqual(heading.name.frame.minX, 49)
  }
}
