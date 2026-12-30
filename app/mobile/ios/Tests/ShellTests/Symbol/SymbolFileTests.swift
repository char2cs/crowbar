import XCTest

@testable import Crowbar

final class SymbolFileTests: XCTestCase {
  func testAnIconIsLookedForInTheFolderOfItsWeightFirst() {
    let cases = [
      ("Trash", "regular/trash"),
      ("GitBranch", "regular/git-branch"),
      ("CircleFill", "fill/circle"),
      ("CaretRightBold", "bold/caret-right"),
    ]
    for (name, place) in cases {
      XCTAssertEqual(SymbolFile(name: name).places.first, place)
    }
  }

  func testTheAppHasTheIconsOfItsOwnButtons() {
    let steps = ThemeStep.allCases.map(\.icon) + Scheme.allCases.map(\.icon)
    let others = ["X", "Check", "CaretDown", "CaretRight", "Plus", "Minus"].map(Symbol.named)
    for symbol in steps + others {
      guard case .named(let name) = symbol else { continue }
      XCTAssertNotNil(SymbolFile(name: name).drawing(in: .main), name)
    }
    XCTAssertNil(SymbolFile(name: "Unheard").drawing(in: .main))
  }
}
