import XCTest

@testable import Crowbar

final class SheetContentTests: XCTestCase {
  func testEachSheetOfTheContractIsReadAndTheKindsAreTheSame() throws {
    for example in try Contract.examples("sheets") {
      XCTAssertNoThrow(try JSONDecoder().decode(SheetContent.self, from: example))
    }
    XCTAssertEqual(SheetContent.variants.kinds, try Contract.kinds("sheets"))
  }

  func testASheetIsMeasuredAgainWhenItsPartsComeOrGo() throws {
    let add: SheetContent = try Contract.read("sheets", "add")
    let models: SheetContent = try Contract.read("sheets", "models")
    let theme: ThemeContent = try Contract.read("sheets", "theme")
    let bare = ThemeContent(title: theme.title, scheme: theme.scheme, colors: nil)
    let dark = ThemeContent(title: theme.title, scheme: .dark, colors: theme.colors)
    let same = [(models, models), (SheetContent.theme(theme), .theme(dark))]
    let other = [
      (add, add), (SheetContent.theme(theme), .theme(bare)), (.theme(bare), .theme(theme)),
    ]
    for (before, now) in same { XCTAssertFalse(now.changesItsHeight(from: before)) }
    for (before, now) in other { XCTAssertTrue(now.changesItsHeight(from: before)) }
  }

  func testEachSheetHasItsStyle() throws {
    let cases: [(String, SheetStyle)] = [
      ("models", .half), ("add", .fitting), ("places", .half), ("settings", .full),
      ("theme", .low),
    ]
    for (kind, style) in cases {
      let sheet: SheetContent = try Contract.read("sheets", kind)
      XCTAssertEqual(sheet.style, style, kind)
    }
  }
}
