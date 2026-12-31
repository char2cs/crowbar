import UIKit
import XCTest

@testable import Crowbar

final class CameraMarksTests: XCTestCase {
  @MainActor
  func testTheMarksStandInTheFourCornersAndNowhereElse() throws {
    let square = CGRect(x: 0, y: 0, width: 236, height: 236)
    let marks = CameraMarks(in: CALayer())
    marks.stand(in: square, ink: .white)
    let shape = marks.shape
    XCTAssertEqual(shape.strokeColor, UIColor.white.cgColor)
    let drawn = try XCTUnwrap(shape.path)
      .copy(
        strokingWithWidth: shape.lineWidth,
        lineCap: .butt,
        lineJoin: .miter,
        miterLimit: 1
      )
    let cases: [(CGPoint, Bool)] = [
      (CGPoint(x: 30, y: 1), true), (CGPoint(x: 1, y: 30), true),
      (CGPoint(x: 206, y: 1), true), (CGPoint(x: 235, y: 30), true),
      (CGPoint(x: 235, y: 206), true), (CGPoint(x: 206, y: 235), true),
      (CGPoint(x: 30, y: 235), true), (CGPoint(x: 1, y: 206), true),
      (CGPoint(x: 118, y: 1), false), (CGPoint(x: 1, y: 118), false),
      (CGPoint(x: 1, y: 1), false), (CGPoint(x: 118, y: 118), false),
    ]
    for (point, isMarked) in cases {
      XCTAssertEqual(drawn.contains(point), isMarked, "\(point)")
    }
  }
}
