import XCTest

final class GadgetTests: XCTestCase {
  func testClickIncrements() {
    XCTAssertEqual(Gadget(clicks: 0).clicked().clicks, 1)
  }
}
