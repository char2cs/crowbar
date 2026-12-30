import UIKit
import XCTest

@testable import Crowbar

final class CrowbarFontTests: XCTestCase {
  func testEachWeightIsItsOwnFileOfTheApp() {
    let cases: [(UIFont.Weight, String)] = [
      (.regular, "CalSansUI-Regular"),
      (.medium, "CalSansUI-Medium"),
      (.semibold, "CalSansUI-SemiBold"),
      (.bold, "CalSansUI-Bold"),
      (.heavy, "CalSansUI-Bold"),
    ]
    for (weight, name) in cases {
      let font = CrowbarFont.uiFont(size: 17, weight: weight)
      XCTAssertEqual(font.fontName, name)
      XCTAssertEqual(font.pointSize, 17)
    }
  }

  func testAHeadingIsInTheSerif() {
    let font = CrowbarFont.headingFont(size: 24)
    XCTAssertEqual(font.fontName, "InstrumentSerif-Regular")
    XCTAssertEqual(font.pointSize, 24)
  }
}
