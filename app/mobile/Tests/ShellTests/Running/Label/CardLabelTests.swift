import UIKit
import XCTest

@testable import Crowbar

final class CardLabelTests: XCTestCase {
  @MainActor
  func testTheWordStandsBetweenTwoRulesAndGrowsWithTheText() {
    let label = CardLabel(frame: .zero)
    let cases: [(CGFloat, CGFloat, CGFloat)] = [(1, 28, 13), (2, 56, 26)]
    for (scale, height, size) in cases {
      label.show("Working", at: scale)
      label.frame = CGRect(x: 0, y: 0, width: 380, height: CardLabel.height(at: scale))
      label.layoutIfNeeded()
      XCTAssertEqual(label.frame.height, height)
      XCTAssertEqual(label.words.font.pointSize, size)
      XCTAssertEqual(label.words.center.x, 190, accuracy: 0.5)
      XCTAssertEqual(label.before.frame.minX, 16 * scale)
      XCTAssertEqual(label.after.frame.maxX, 380 - 16 * scale)
      XCTAssertEqual(label.before.frame.height, 9 * scale)
      XCTAssertLessThan(label.before.frame.maxX, label.words.frame.minX)
    }
    XCTAssertTrue(label.isAccessibilityElement)
    XCTAssertEqual(label.accessibilityTraits, .header)
    XCTAssertEqual(label.accessibilityLabel, "Working")
    label.show(nil, at: 1)
    XCTAssertFalse(label.isAccessibilityElement)
  }
}
