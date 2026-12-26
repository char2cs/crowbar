import SwiftUI
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class CrowbarHeadingModifierTests: XCTestCase {
  private let cases: [(CGFloat, Font.TextStyle)] = [
    (20, .title),
    (28, .largeTitle),
    (16, .body),
  ]

  func testHeadingRendersTallerAsTheRequestedSizeGrows() {
    var heights: [CGFloat] = []
    for (size, style) in cases {
      let modifier = CrowbarHeadingModifier(size: size, style: style)
      let host = UIHostingController(rootView: Text("Crowbar").modifier(modifier))
      heights.append(host.view.sizeThatFits(CGSize(width: 300, height: 300)).height)
    }
    XCTAssertTrue(heights.allSatisfy { $0 > 0 })
    XCTAssertGreaterThan(heights[1], heights[2])
  }
}
