import UIKit
import XCTest

@testable import Crowbar

final class SurroundingsTests: XCTestCase {
  @MainActor
  func testTheStyleOfTheViewIsTold() {
    let cases: [(UIUserInterfaceStyle, Bool)] = [(.dark, true), (.light, false)]
    for (style, isDark) in cases {
      let stage = Stage.lit()
      stage.window.overrideUserInterfaceStyle = style
      stage.window.isHidden = false
      stage.view.updateTraitsIfNeeded()
      XCTAssertEqual(Surroundings(around: stage.view).dark, isDark)
    }
  }
}
