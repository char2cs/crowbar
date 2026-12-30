import XCTest

@testable import Crowbar

final class SymbolElementTests: XCTestCase {
  func testAnElementIsDrawnOnlyWhenItHasAShape() {
    let cases: [(String, Double?)] = [
      (#"path d="M0 0L4 0" opacity="0.5"/>"#, 0.5),
      (#"rect x="1" y="1" width="2" height="2"/>"#, 1),
      (#"path/>"#, nil),
      (#"g opacity="0.5">"#, nil),
    ]
    for (text, opacity) in cases {
      let stroke = SymbolElement(text: text[...]).stroke(width: nil)
      XCTAssertEqual(stroke?.opacity, opacity, text)
    }
  }
}
