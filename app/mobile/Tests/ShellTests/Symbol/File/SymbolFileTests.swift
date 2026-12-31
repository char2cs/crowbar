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

  func testEveryIconOfTheAppHasADrawing() throws {
    let folder = try XCTUnwrap(Bundle.main.resourceURL).appendingPathComponent("icons")
    let files = try XCTUnwrap(FileManager.default.enumerator(atPath: folder.path))
      .compactMap { $0 as? String }
      .filter { $0.hasSuffix(".svg") }
    XCTAssertFalse(files.isEmpty)
    for file in files {
      let text = try String(contentsOf: folder.appendingPathComponent(file), encoding: .utf8)
      let drawing = try XCTUnwrap(SymbolDrawing(text), file)
      XCTAssertFalse(drawing.strokes.isEmpty, file)
      XCTAssertFalse(drawing.strokes.contains { $0.path.isEmpty }, file)
    }
  }

  func testTheAppHasTheIconsOfItsOwnButtons() throws {
    let own = OwnSymbol.allCases.map(\.rawValue)
    XCTAssertEqual(Set(own), try Contract.names("ownSymbols"))
    for name in own {
      XCTAssertNotNil(SymbolFile(name: name).drawing(in: .main), name)
    }
    XCTAssertNil(SymbolFile(name: "Unheard").drawing(in: .main))
  }
}
