import UIKit
import XCTest

@testable import Crowbar

final class GlassTextTests: XCTestCase {
  private struct Case {
    let text: GlassText
    let font: String
  }

  @MainActor
  func testAWordAndANameHaveTheirFontsAndTheColorOfTheText() {
    let host = UIView()
    host.tintColor = .systemGreen
    let cases = [
      Case(text: .word(), font: "CalSansUI-Medium"),
      Case(text: .plain(), font: "CalSansUI-Regular"),
      Case(text: .name(), font: "InstrumentSerif-Regular"),
    ]
    for item in cases {
      host.addSubview(item.text)
      XCTAssertEqual(item.text.font.fontName, item.font)
      XCTAssertEqual(item.text.textColor, host.tintColor)
    }
  }
}
