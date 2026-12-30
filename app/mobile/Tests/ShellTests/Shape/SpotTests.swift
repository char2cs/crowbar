import XCTest

@testable import Crowbar

final class SpotTests: XCTestCase {
  func testASpotIsWrittenAsXAndY() throws {
    let written = try JSONEncoder().encode(Spot(CGPoint(x: 3, y: 40)))
    let read = try JSONDecoder().decode([String: Double].self, from: written)
    XCTAssertEqual(read, ["x": 3, "y": 40])
  }
}
