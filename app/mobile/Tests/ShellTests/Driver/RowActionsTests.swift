import UIKit
import XCTest

@testable import Crowbar

final class RowActionsTests: XCTestCase {
  private static let row = """
    {"id":"one","corner":0,"movable":true,"frame":{"x":0,"y":0,"width":1,"height":1},"groups":[
      {"entries":[
        {"id":"0 Rename","title":"Rename","role":"plain","enabled":true},
        {"id":"1 Move","title":"Move to…","role":"plain","enabled":true,"groups":[
          {"entries":[{"id":"1.0 Later","title":"Later","role":"plain","enabled":true}]}]},
        {"id":"2 Import","title":"Import","detail":"Busy","role":"plain","enabled":false}]},
      {"entries":[{"id":"4 Discard","title":"Discard…","role":"dangerous","enabled":true}]}]}
    """

  @MainActor
  func testEveryEntryOfTheMenuIsAnAction() throws {
    let row = try JSONDecoder().decode(HeldRow.self, from: Data(Self.row.utf8))
    let rust = Rust()
    let actions = RowActions(row: row, say: rust.say).all
    XCTAssertEqual(
      actions.map(\.name),
      ["Rename", "Move to… Later", "Import, Busy, dimmed", "Discard…"]
    )
    let done = actions.map { $0.actionHandler?($0) }
    XCTAssertEqual(done, [true, true, false, true])
    let picked = ["0 Rename", "1.0 Later", "4 Discard"]
    XCTAssertEqual(rust.told, picked.map { .pickEntry(menu: "one", entry: $0) })
  }
}
