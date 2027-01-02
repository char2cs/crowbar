import CoreGraphics
import XCTest

@testable import Crowbar

final class CardShapeTests: XCTestCase {
  private static let shape = CardShape(screen: CGSize(width: 400, height: 800), control: 50)

  func testItStandsTenFromTheEdgesAndGrowsFromItsControlsToBelowTheTop() {
    let cases: [(CGFloat, CGRect)] = [
      (0, CGRect(x: 10, y: 700, width: 380, height: 90)),
      (0.5, CGRect(x: 10, y: 379, width: 380, height: 411)),
      (1, CGRect(x: 10, y: 58, width: 380, height: 732)),
    ]
    for (progress, frame) in cases {
      XCTAssertEqual(Self.shape.frame(at: progress), frame, "\(progress)")
      XCTAssertEqual(Self.shape.progress(of: frame.height), progress, accuracy: 0.001)
    }
  }

  func testItsRowsStandUnderTheWordAndTheButtonsTwentyInside() {
    let cases: [(CGFloat, CGFloat, CGFloat)] = [(0, 0, 90), (156, 28, 272), (52, 56, 196)]
    for (rows, head, closed) in cases {
      let shape = CardShape(screen: .zero, control: 50, rows: rows, head: head)
      XCTAssertEqual(shape.closed, closed, "\(rows) \(head)")
    }
  }

  func testAScreenWithNoRoomToGrowIsClosed() {
    let shape = CardShape(screen: .zero, control: 50)
    XCTAssertEqual(shape.progress(of: 90), 0)
  }
}
