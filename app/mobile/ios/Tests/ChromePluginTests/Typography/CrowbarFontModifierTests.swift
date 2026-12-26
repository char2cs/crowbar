import SwiftUI
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class CrowbarFontModifierTests: XCTestCase {
  private let cases: [(Font.TextStyle, Font.Weight)] = [
    (.largeTitle, .bold),
    (.title, .semibold),
    (.title2, .medium),
    (.title3, .regular),
    (.body, .regular),
    (.callout, .medium),
    (.footnote, .regular),
    (.caption, .heavy),
  ]

  func testEveryStyleKeepsItsWeightAndRendersWithAHeight() {
    for (style, weight) in cases {
      let modifier = CrowbarFontModifier(style: style, weight: weight)
      XCTAssertEqual(modifier.weight, weight)
      let host = UIHostingController(rootView: Text("Crowbar").modifier(modifier))
      let size = host.view.sizeThatFits(CGSize(width: 300, height: 300))
      XCTAssertGreaterThan(size.height, 0)
    }
  }
}
