import XCTest

@testable import Crowbar

final class GripTests: XCTestCase {
  func testAPartIsHeldUntilTheTouchEndsAndTheNextTouchTakesItsOwn() {
    var grip = Grip<Int>()
    XCTAssertNil(grip.move(nil))
    XCTAssertNil(grip.end())
    for part in [1, 2] {
      XCTAssertEqual(grip.move(part), .began)
      XCTAssertEqual(grip.move(part + 1), .moved)
      XCTAssertEqual(grip.part, part)
      XCTAssertEqual(grip.end(), part)
      XCTAssertNil(grip.end())
    }
  }
}
