import SwiftUI
import XCTest

@testable import Crowbar

final class SchemeCardsTests: XCTestCase {
  @MainActor
  func testTheChoicesStandUnderEachOtherOnlyWhenTheTextIsLarge() {
    let choice = ChoiceSetting(id: "look", label: "Look", choices: [], chosen: "auto")
    let cards = SchemeCards(schemes: Scheme.allCases, setting: choice) { _ in }
    let all = CGFloat(Scheme.allCases.count) * Metric.previewHeight
    let cases: [(DynamicTypeSize, Bool)] = [
      (.large, false), (.xxxLarge, false), (.accessibility1, true), (.accessibility5, true),
    ]
    for (size, isStacked) in cases {
      let height = Sized(textSize: size).height(cards)
      XCTAssertEqual(height > all, isStacked, "\(size) \(height)")
    }
  }
}
