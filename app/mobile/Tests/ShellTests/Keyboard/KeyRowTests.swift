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

  @MainActor
  func testTheRowEndsWithAWholeKeyWhereverItComesToRest() {
    let stage = Stage.lit()
    let host = stage.view
    let row = KeyRow(in: host, above: host.keyboardLayoutGuide, say: Rust().say)
    row.follow(
      (0..<20).map { ActionButton(id: "\($0)", title: "esc", role: .plain, enabled: true) }
    )
    stage.window.layoutIfNeeded()
    let keys = row.subviews.compactMap { $0 as? UIStackView }.flatMap(\.arrangedSubviews)
    for from in [0, 30, 200, 400] as [CGFloat] {
      var rest = CGPoint(x: from, y: 0)
      row.scrollViewWillEndDragging(row, withVelocity: .zero, targetContentOffset: &rest)
      row.contentOffset = rest
      row.layoutIfNeeded()
      XCTAssertEqual(keys.filter { isCut($0, by: row) }, [], "from \(from)")
    }
  }

  @MainActor
  private func isCut(
    _ key: UIView,
    by row: KeyRow
  ) -> Bool {
    let frame = row.convert(key.bounds, from: key).insetBy(dx: 0.5, dy: 0)
    return frame.intersects(row.bounds) && !row.bounds.contains(frame)
  }
}
