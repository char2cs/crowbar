import SwiftUI
import XCTest

@testable import Crowbar

final class SymbolViewTests: XCTestCase {
  private struct Case {
    let name: String
    let size: DynamicTypeSize
    let widths: ClosedRange<CGFloat>
  }

  @MainActor
  func testAnIconKeepsItsPlaceAndGrowsWithTheTextSize() {
    let cases = [
      Case(name: "Plus", size: .large, widths: 18...18),
      Case(name: "Unheard", size: .large, widths: 18...18),
      Case(name: "Plus", size: .accessibility3, widths: 19...80),
    ]
    for item in cases {
      let icon = SymbolView(.named(item.name), side: 18)
        .environment(SymbolShelf(.main))
        .dynamicTypeSize(item.size)
      let shown = UIHostingController(rootView: icon)
        .sizeThatFits(in: CGSize(width: 100, height: 100))
      XCTAssertTrue(item.widths.contains(shown.width), "\(item.name) \(shown)")
    }
  }
}
