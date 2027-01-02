import UIKit
import XCTest

@testable import Crowbar

final class KeyRowTests: XCTestCase {
  @MainActor
  func testEachKeyTellsRustItsIdAndAnEmptyRowHasNoHeight() throws {
    let rust = Rust()
    let stage = Stage.lit()
    let host = stage.view
    let row = KeyRow(in: host, above: host.keyboardLayoutGuide, say: rust.say)
    let request: KeyRowRequest = try Contract.read("requests", "keys")
    XCTAssertEqual(row.height, 0)
    XCTAssertFalse(row.scrollsToTop, "The status bar leads only one page to its top")
    row.follow(request.items)
    XCTAssertGreaterThan(row.height, 0)
    let keys = row.subviews.compactMap { $0 as? UIStackView }.flatMap(\.arrangedSubviews)
    stage.window.layoutIfNeeded()
    for key in keys {
      XCTAssertGreaterThanOrEqual(min(key.frame.width, key.frame.height) + 0.01, 44)
    }
    for case let key as UIButton in keys { key.sendActions(for: .primaryActionTriggered) }
    XCTAssertEqual(rust.told, request.items.map { .press(id: $0.id) })
    row.follow([])
    XCTAssertEqual(row.height, 0)
  }
}
