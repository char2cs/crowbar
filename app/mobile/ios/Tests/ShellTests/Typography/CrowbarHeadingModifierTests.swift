import SwiftUI
import XCTest

@testable import Crowbar

final class CrowbarHeadingModifierTests: XCTestCase {
  @MainActor
  func testAHeadingIsAsTallAsItsSizeAsks() {
    let heights = [16, 20, 28]
      .map { size in
        let modifier = CrowbarHeadingModifier(size: size, style: .title)
        let view = UIHostingController(rootView: Text("Crowbar").modifier(modifier))
        return view.sizeThatFits(in: CGSize(width: 400, height: 400)).height
      }
    XCTAssertEqual(heights, heights.sorted())
    XCTAssertEqual(Set(heights).count, heights.count)
  }
}
