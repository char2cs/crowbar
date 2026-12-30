import UIKit
import XCTest

@testable import Crowbar

final class AnchorMenuTests: XCTestCase {
  @MainActor
  func testTheMenuHangsWhereRustSays() throws {
    let stage = Stage.lit()
    let symbols = SymbolShelf(.main)
    let request: MenuRequest = try Contract.read("requests", "menu")
    AnchorMenu(in: stage.view, symbols: symbols) { _ in }.show(request)
    let anchor = try XCTUnwrap(stage.view.subviews.last as? MenuAnchor)
    XCTAssertEqual(anchor.frame, request.anchor.rect)
    XCTAssertEqual(anchor.menu?.children.count, request.groups.count)
  }
}
