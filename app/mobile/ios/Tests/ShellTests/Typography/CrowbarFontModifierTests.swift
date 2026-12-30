import SwiftUI
import XCTest

@testable import Crowbar

final class CrowbarFontModifierTests: XCTestCase {
  @MainActor
  func testTextGrowsWithTheTextSizeOfThePhone() {
    let cases: [Font.TextStyle] = [.title3, .headline, .body, .subheadline, .footnote, .caption]
    for style in cases {
      let modifier = CrowbarFontModifier(style: style, weight: .regular)
      let usual = height(Text("Crowbar").modifier(modifier).dynamicTypeSize(.large))
      let huge = height(Text("Crowbar").modifier(modifier).dynamicTypeSize(.accessibility3))
      XCTAssertGreaterThan(usual, 0)
      XCTAssertGreaterThan(huge, usual)
    }
  }

  @MainActor
  private func height(_ view: some View) -> CGFloat {
    UIHostingController(rootView: view)
      .sizeThatFits(in: CGSize(width: 400, height: 400))
      .height
  }
}
