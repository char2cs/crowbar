import CoreGraphics
import XCTest

@testable import Crowbar

final class CardShapeTests: XCTestCase {
  private static let shape = CardShape(screen: CGSize(width: 400, height: 800), control: 50)

  func testItStandsTenFromTheEdgesAndGrowsFromItsControlsToBelowTheTop() {
    let cases: [(CGFloat, CGRect)] = [
      (0, CGRect(x: 10, y: 706, width: 380, height: 84)),
      (0.5, CGRect(x: 10, y: 382, width: 380, height: 408)),
      (1, CGRect(x: 10, y: 58, width: 380, height: 732)),
    ]
    for (progress, frame) in cases {
      XCTAssertEqual(Self.shape.frame(at: progress), frame, "\(progress)")
      XCTAssertEqual(Self.shape.progress(of: frame.height), progress, accuracy: 0.001)
    }
  }

  func testAScreenWithNoRoomToGrowIsClosed() {
    let shape = CardShape(screen: .zero, control: 50)
    XCTAssertEqual(shape.progress(of: 84), 0)
  }
}
