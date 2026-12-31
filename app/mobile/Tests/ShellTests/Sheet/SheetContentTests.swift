import XCTest

@testable import Crowbar

final class SheetContentTests: XCTestCase {
  func testEachSheetOfTheContractIsReadAndTheKindsAreTheSame() throws {
    for example in try Contract.examples("sheets") {
      XCTAssertNoThrow(try JSONDecoder().decode(SheetContent.self, from: example))
    }
    XCTAssertEqual(SheetContent.variants.kinds, try Contract.kinds("sheets"))
  }

  func testEachSheetHasItsStyle() throws {
    let cases: [(String, SheetStyle)] = [
      ("models", .half), ("add", .fitting), ("places", .half), ("settings", .full),
      ("theme", .clear),
    ]
    for (kind, style) in cases {
      let sheet: SheetContent = try Contract.read("sheets", kind)
      XCTAssertEqual(sheet.style, style, kind)
    }
  }
}
