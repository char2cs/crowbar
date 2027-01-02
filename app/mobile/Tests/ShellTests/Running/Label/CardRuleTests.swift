import UIKit
import XCTest

@testable import Crowbar

final class CardRuleTests: XCTestCase {
  @MainActor
  func testOnlyWholeWavesFillTheLine() {
    let cases: [(CGFloat, Int)] = [(100, 10), (148, 14), (151, 16), (5, 2)]
    for (width, halves) in cases {
      let arcs = CardRule.arcs(across: width)
      XCTAssertEqual(arcs.count, halves, "\(width)")
      XCTAssertEqual(arcs.last?.end.x ?? 0, width, accuracy: 0.01, "\(width)")
      XCTAssertEqual(arcs.prefix(2).map(\.over.y), [0.5, 8.5], "\(width)")
    }
  }

  @MainActor
  func testWithoutRoomItDrawsNothing() {
    let cases: [(CGFloat, Bool)] = [(0, false), (100, true)]
    for (width, isDrawn) in cases {
      let rule = CardRule(frame: CGRect(x: 0, y: 0, width: width, height: 9))
      rule.layoutIfNeeded()
      XCTAssertEqual(rule.stroke.path != nil, isDrawn, "\(width)")
    }
  }
}
