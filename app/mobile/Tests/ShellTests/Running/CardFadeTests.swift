import UIKit
import XCTest

@testable import Crowbar

final class CardFadeTests: XCTestCase {
  func testWhatLeavesIsGoneBeforeWhatComesBegins() {
    let cases: [(CGFloat, CGFloat, CGFloat)] = [
      (0, 1, 0), (0.25, 0.5, 0), (0.5, 0, 0), (0.75, 0, 0.5), (1, 0, 1),
    ]
    for (raised, early, late) in cases {
      XCTAssertEqual(CardFade.early(raised), early, accuracy: 0.001, "\(raised)")
      XCTAssertEqual(CardFade.late(raised), late, accuracy: 0.001, "\(raised)")
    }
  }

  func testItsRowsStandBeforeTheSearchComes() {
    let cases: [(CGFloat, CGFloat, CGFloat)] = [
      (-0.01, 0, 0), (0.3, 0.5, 0), (0.6, 1, 0), (0.8, 1, 0.5), (1, 1, 1),
    ]
    for (raised, slid, shown) in cases {
      XCTAssertEqual(CardFade.slid(raised), slid, accuracy: 0.001, "\(raised)")
      XCTAssertEqual(CardFade.shown(raised), shown, accuracy: 0.001, "\(raised)")
    }
  }
}
