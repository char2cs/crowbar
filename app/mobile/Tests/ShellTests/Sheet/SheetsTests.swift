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
  func testWhatIsStillBeingWrittenIsSaidBeforeTheSheetIsClosed() throws {
    let request: SheetRequest = try Contract.read("requests", "show")
    let closes: [@MainActor (Covers, UIHostingController<SheetView>) -> Void] = [
      { $1.rootView.model.close() }, { $0.leave($1) },
    ]
    for close in closes {
      let (root, rust) = (HandController(), Rust())
      let covers = Covers(over: root, moves: HandController.moves)
      let sheets = sheets(over: covers, rust)
      sheets.show(request)
      root.arrive()
      let open = try XCTUnwrap(root.shown as? UIHostingController<SheetView>)
      let draft = Draft()
      let setting = TextSetting(id: "branch", label: "Branch", text: "", placeholder: nil)
      draft.follow(.text(setting))
      open.rootView.model.pen.take(draft)
      draft.text = "main"
      close(covers, open)
      XCTAssertEqual(
        rust.told,
        [.set(id: "branch", value: .text("main")), .closed(id: request.id)]
      )
    }
  }

  @MainActor
  func testASheetThatRustChangesWhileAFingerClosesItIsClosedOnce() throws {
    let (root, rust) = (HandController(), Rust())
    let covers = Covers(over: root, moves: HandController.moves)
    let sheets = sheets(over: covers, rust)
    let request: SheetRequest = try Contract.read("requests", "show")
    let theme: SheetContent = try Contract.read("sheets", "theme")
    sheets.show(request)
    root.arrive()
    let open = try XCTUnwrap(root.shown as? UIHostingController<SheetView>)
    let closing = UIPresentationController(presentedViewController: open, presenting: root)
    covers.presentationControllerWillDismiss(closing)
    sheets.change(SheetRequest(id: request.id, sheet: theme))
    XCTAssertEqual(open.rootView.model.content, theme)
    root.lose()
    covers.presentationControllerDidDismiss(closing)
    sheets.change(request)
    sheets.close(request.id)
    XCTAssertEqual(open.rootView.model.content, theme)
    XCTAssertNil(root.shown)
    XCTAssertEqual(rust.told, [.closed(id: request.id)])
  }

  @MainActor
  private func sheets(
    over root: UIViewController,
    _ rust: Rust
  ) -> Sheets {
    sheets(over: Covers(over: root, moves: HandController.moves), rust)
  }

  @MainActor
  private func sheets(
    over covers: Covers,
    _ rust: Rust
  ) -> Sheets {
    Sheets(
      over: covers,
      art: SheetArt(look: Look(), symbols: SymbolShelf(.main)),
      picks: Picks(over: covers, say: rust.say),
      say: rust.say
    )
  }
}
