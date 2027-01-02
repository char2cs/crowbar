import UIKit
import XCTest

@testable import Crowbar

final class RowHoldTests: XCTestCase {
  private static let screen = CGRect(x: 0, y: 0, width: 400, height: 800)

  private struct Case {
    let answer: Data
    let opens: Bool
    let told: Message?
  }

  @MainActor
  func testAHeldRowHasAMenuOnlyWhenRustSendsOne() throws {
    let bare = """
      {"kind":"row","row":{"id":"one","corner":0,"groups":[],"movable":true,\
      "frame":{"x":0,"y":0,"width":1,"height":1}}}
      """
    let cases = [
      Case(
        answer: try Contract.example("requests", "row"),
        opens: true,
        told: .menuClosed(menu: "thread-1")
      ),
      Case(answer: Data(bare.utf8), opens: false, told: nil),
      Case(answer: Data(#"{"kind":"row","row":null}"#.utf8), opens: false, told: nil),
    ]
    let host = UIView(frame: Self.screen)
    for item in cases {
      let rust = Rust(answering: item.answer)
      let hold = hold(rust, in: host)
      let interaction = UIContextMenuInteraction(delegate: hold)
      let menu = hold.contextMenuInteraction(interaction, configurationForMenuAtLocation: .zero)
      XCTAssertEqual(menu != nil, item.opens)
      hold.contextMenuInteraction(
        interaction,
        willEndFor: menu ?? UIContextMenuConfiguration(identifier: nil),
        animator: nil
      )
      XCTAssertEqual(rust.told, [.findRow(place: Spot(.zero))] + [item.told].compactMap { $0 })
    }
  }

  @MainActor
  func testAMenuDoesNotDependOnThePictureOfItsRow() throws {
    let stage = Stage.lit()
    let rust = Rust(answering: try Contract.example("requests", "row"))
    let hold = hold(rust, in: stage.view)
    let interaction = UIContextMenuInteraction(delegate: hold)
    let menu = try XCTUnwrap(
      hold.contextMenuInteraction(interaction, configurationForMenuAtLocation: .zero)
    )
    let preview = hold.contextMenuInteraction(
      interaction,
      configuration: menu,
      highlightPreviewForItemWithIdentifier: menu.identifier
    )
    XCTAssertIdentical(try XCTUnwrap(preview).view, stage.view)
  }

  @MainActor
  func testARowOfTheRunningCardHasItsMenuFromRustToo() throws {
    let stage = Stage.lit()
    let rust = Rust(answering: try Contract.example("requests", "row"))
    let hold = hold(rust, in: stage.view)
    let list = RunningList(symbols: SymbolShelf(.main), say: rust.say)
    list.frame = CGRect(x: 10, y: 600, width: 380, height: 156)
    stage.view.addSubview(list)
    list.show(try Contract.read("requests", "running"))
    hold.watch(list)
    let interaction = try XCTUnwrap(
      list.interactions.lazy.compactMap { $0 as? UIContextMenuInteraction }.first
    )
    let menu = hold.contextMenuInteraction(
      interaction,
      configurationForMenuAtLocation: CGPoint(x: 100, y: 78)
    )
    XCTAssertNotNil(menu)
    let frame = Frame(left: 10, top: 652, width: 380, height: 52)
    XCTAssertEqual(rust.told, [.holdRunning(row: "row home tide", frame: frame)])
  }

  @MainActor
  private func hold(
    _ rust: Rust,
    in host: UIView
  ) -> RowHold {
    RowHold(
      in: host,
      symbols: SymbolShelf(.main),
      pictures: RowPictures { _, _ in nil },
      wire: Wire(ask: rust.ask, say: rust.say)
    )
  }
}
