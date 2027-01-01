import XCTest

@testable import Crowbar

final class StrengthRailTests: XCTestCase {
  func testTheThumbStandsUnderTheFinger() {
    let rail = StrengthRail(width: 214)
    let cases: [(CGFloat, Double)] = [(7, 0), (107, 0.5), (207, 1)]
    for (place, share) in cases {
      XCTAssertEqual(rail.share(at: place), share)
      XCTAssertEqual(rail.offset(at: share), place - StrengthRail.thumb / 2)
      XCTAssertEqual(rail.middle(at: share), place)
    }
  }
}
