import SwiftUI
import XCTest

@testable import Crowbar

final class SheetsTests: XCTestCase {
  @MainActor
  func testASheetOpensOnceChangesAndClosesByItsId() throws {
    let root = HandController()
    let sheets = sheets(over: root, Rust())
    let request: SheetRequest = try Contract.read("requests", "show")
    let theme: SheetContent = try Contract.read("sheets", "theme")
    sheets.show(request)
    let open = try XCTUnwrap(root.shown as? UIHostingController<SheetView>)
    root.arrive()
    sheets.show(SheetRequest(id: request.id, sheet: theme))
    XCTAssertIdentical(root.shown, open)
    XCTAssertEqual(open.rootView.model.content, theme)
    sheets.change(SheetRequest(id: "another", sheet: request.sheet))
    XCTAssertEqual(open.rootView.model.content, theme)
  }

  @MainActor
  func testRustHearsOnceThatASheetClosedUnlessItClosedItItself() throws {
    let request: SheetRequest = try Contract.read("requests", "show")
    let cases: [(close: @MainActor (Sheets, SheetView) -> Void, told: [Message])] = [
      ({ _, view in view.model.close() }, [.closed(id: request.id)]),
      ({ sheets, _ in sheets.close(request.id) }, []),
      ({ sheets, _ in sheets.close("another") }, []),
    ]
    for item in cases {
      let (root, rust) = (HandController(), Rust())
      let sheets = sheets(over: root, rust)
      sheets.show(request)
      root.arrive()
      let open = try XCTUnwrap(root.shown as? UIHostingController<SheetView>)
      item.close(sheets, open.rootView)
      XCTAssertEqual(rust.told, item.told)
    }
  }

  @MainActor
  private func sheets(
    over root: UIViewController,
    _ rust: Rust
  ) -> Sheets {
    let covers = Covers(over: root, moves: HandController.moves)
    return Sheets(
      over: covers,
      art: SheetArt(look: Look(), symbols: SymbolShelf(.main)),
      picks: Picks(over: covers, say: rust.say),
      say: rust.say
    )
  }
}
