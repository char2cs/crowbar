import XCTest

@testable import Crowbar

final class SymbolDrawingTests: XCTestCase {
  func testAFileIsReadIntoItsStrokes() throws {
    let text = """
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" stroke-width="2">\
      <path d="M0 0L4 4" opacity="0.2"/><rect x="1" y="2" width="3" height="4" rx="1"/></svg>
      """
    let drawing = try XCTUnwrap(SymbolDrawing(text))
    XCTAssertEqual(drawing.side, 24)
    XCTAssertEqual(drawing.strokes.map(\.opacity), [0.2, 1])
    XCTAssertEqual(drawing.strokes.map(\.width), [2, 2])
    XCTAssertEqual(drawing.strokes.last?.path.boundingRect.width, 3)
    XCTAssertNil(SymbolDrawing("<html></html>"))
  }
}
