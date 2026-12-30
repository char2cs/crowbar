import UIKit
import XCTest

@testable import Crowbar

final class MenuMakerTests: XCTestCase {
  @MainActor
  func testAMenuIsMadeOfItsGroupsAndTheMenusInThem() throws {
    let request: MenuRequest = try Contract.read("requests", "menu")
    let menu = maker(Rust()).menu(request.groups)
    let sections = menu.children.compactMap { $0 as? UIMenu }
    XCTAssertEqual(sections.map(\.title), ["Thread", "Remove"])
    XCTAssertEqual(sections.map(\.options), [.displayInline, .displayInline])
    let actions = sections.flatMap(\.children).compactMap { $0 as? UIAction }
    XCTAssertEqual(actions.map(\.title), ["Rename", "Fork", "Delete"])
    XCTAssertEqual(actions.map(\.attributes), [[], .disabled, .destructive])
    let inner = try XCTUnwrap(sections[0].children.last as? UIMenu)
    let entries = inner.children.compactMap { $0 as? UIMenu }.flatMap(\.children)
    XCTAssertEqual(inner.title, "Move to")
    XCTAssertEqual(entries.map(\.title), ["Later"])
  }

  @MainActor
  func testAnEntryTellsRustThatItWasPicked() throws {
    let rust = Rust()
    let request: MenuRequest = try Contract.read("requests", "menu")
    let section = maker(rust).menu(request.groups).children.first as? UIMenu
    let rename = try XCTUnwrap(section?.children.first as? UIAction)
    rename.performWithSender(nil, target: nil)
    XCTAssertEqual(rust.told, [.pickEntry(menu: "new-tab", entry: "rename")])
  }

  @MainActor
  private func maker(_ rust: Rust) -> MenuMaker {
    MenuMaker(menu: "new-tab", symbols: SymbolShelf(.main), say: rust.say)
  }
}
