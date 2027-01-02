import XCTest

@testable import Crowbar

final class GroundFillTests: XCTestCase {
  func testTheGroundOfTheContractHasAPictureBelowAndAColorAbove() throws {
    let ground: RunningGround = try Contract.read("requests", "runningGround")
    guard case .wash = ground.below.fill else { return XCTFail("\(ground.below.fill)") }
    guard case .solid = ground.above?.fill else { return XCTFail("no second ground") }
    XCTAssertEqual(ground.below.grain?.scale, 3)
    XCTAssertEqual(GroundFill.variants.kinds, ["solid", "wash"])
  }
}
