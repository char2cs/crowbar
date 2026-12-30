import XCTest

@testable import Crowbar

final class SymbolTests: XCTestCase {
  func testEachIconOfTheContractIsReadAndTheKindsAreTheSame() throws {
    let cases: [(String, Symbol)] = [
      ("symbol", .named("Trash")),
      ("picture", .picture(Data([137, 80, 78, 71, 13, 10, 26, 10]))),
    ]
    for (kind, symbol) in cases {
      let read: Symbol = try Contract.read("icons", kind)
      XCTAssertEqual(read, symbol)
    }
    XCTAssertEqual(Symbol.variants.kinds, try Contract.kinds("icons"))
  }
}
