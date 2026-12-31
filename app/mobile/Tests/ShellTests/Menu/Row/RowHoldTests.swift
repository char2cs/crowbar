import UIKit
import XCTest

@testable import Crowbar

final class RowHoldTests: XCTestCase {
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
    for item in cases {
      let rust = Rust(answering: item.answer)
      let hold = hold(rust)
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
  private func hold(_ rust: Rust) -> RowHold {
    RowHold(
      in: UIView(),
      symbols: SymbolShelf(.main),
      pictures: RowPictures(),
      wire: Wire(ask: rust.ask, say: rust.say)
    )
  }
}
