import CoreGraphics
import XCTest

@testable import Crowbar

final class SymbolArcTests: XCTestCase {
  private struct Case {
    let numbers: [Double]
    let end: CGPoint
    let pieces: Int
    let height: CGFloat
  }

  private let cases = [
    Case(numbers: [5, 5, 0, 0, 1], end: CGPoint(x: 10, y: 0), pieces: 2, height: -5),
    Case(numbers: [5, 5, 0, 0, 0], end: CGPoint(x: 10, y: 0), pieces: 2, height: 5),
    Case(numbers: [5, 5, 0, 0, 1], end: CGPoint(x: 5, y: 5), pieces: 1, height: 5),
    Case(numbers: [5, 5, 0, 1, 1], end: CGPoint(x: 5, y: 5), pieces: 3, height: -5),
    Case(numbers: [1, 1, 0, 0, 1], end: CGPoint(x: 10, y: 0), pieces: 2, height: -5),
  ]

  func testAnArcIsCutIntoQuartersAndEndsWhereItShould() throws {
    for item in cases {
      let arc = try XCTUnwrap(SymbolArc(item.numbers, from: .zero, to: item.end))
      XCTAssertEqual(arc.pieces.count, item.pieces)
      let end = try XCTUnwrap(arc.pieces.last?.end)
      XCTAssertEqual(end.x, item.end.x, accuracy: 1e-9)
      XCTAssertEqual(end.y, item.end.y, accuracy: 1e-9)
      XCTAssertEqual(arc.pieces[0].end.y, item.height, accuracy: 1e-9)
    }
  }

  func testAnArcWithoutASizeIsNone() {
    XCTAssertNil(SymbolArc([0, 5, 0, 0, 1], from: .zero, to: CGPoint(x: 1, y: 1)))
    XCTAssertNil(SymbolArc([5, 5, 0, 0, 1], from: .zero, to: .zero))
  }
}
