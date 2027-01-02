import QuartzCore
import XCTest

@testable import Crowbar

final class CardTrackLayerTests: XCTestCase {
  func testItIsDrawnAgainForEveryProgress() {
    let cases: [(String, Bool)] = [("progress", true), ("nothing of it", false)]
    for (key, isDrawn) in cases {
      XCTAssertEqual(CardTrackLayer.needsDisplay(forKey: key), isDrawn, key)
    }
  }
}
