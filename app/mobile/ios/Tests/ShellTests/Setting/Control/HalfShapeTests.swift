import SwiftUI
import XCTest

@testable import Crowbar

final class HalfShapeTests: XCTestCase {
  func testTheHalfIsTheLowerRightOne() {
    let rect = CGRect(x: 0, y: 0, width: 10, height: 20)
    let path = HalfShape().path(in: rect)
    XCTAssertEqual(path.boundingRect, rect)
    let cases = [(CGPoint(x: 9, y: 18), true), (CGPoint(x: 1, y: 2), false)]
    for (point, isInside) in cases {
      XCTAssertEqual(path.contains(point), isInside)
    }
  }
}
