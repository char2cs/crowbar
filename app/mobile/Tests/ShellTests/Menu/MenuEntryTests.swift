import XCTest

@testable import Crowbar

final class MenuEntryTests: XCTestCase {
  func testAnEntryHasAMenuOfItsOwnOnlyWhenRustSendsOne() throws {
    let request: MenuRequest = try Contract.read("requests", "menu")
    let entries = request.groups.flatMap(\.entries)
    XCTAssertEqual(entries.map(\.id), ["rename", "fork", "move", "delete"])
    XCTAssertEqual(entries.map { $0.groups?.count }, [nil, nil, 1, nil])
  }
}
