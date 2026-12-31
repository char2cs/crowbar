import UIKit
import XCTest

@testable import Crowbar

final class HeaderButtonTests: XCTestCase {
  @MainActor
  func testAButtonIsChosenOrOff() {
    let made = button(in: Stage.lit())
    let cases: [([ElementState], Bool, Bool)] = [
      ([], false, true), ([.selected], true, true), ([.disabled], false, false),
    ]
    for (states, isSelected, isEnabled) in cases {
      made.show(item(states))
      XCTAssertEqual(made.button.isSelected, isSelected)
      XCTAssertEqual(made.button.isEnabled, isEnabled)
    }
  }

  @MainActor
  func testTheGlassIsRoundAndTakesNoTouchOnceItLeaves() {
    let made = button(in: Stage.lit())
    made.show(item([]))
    made.come()
    XCTAssertEqual(made.button.configuration?.cornerStyle, .capsule)
    XCTAssertTrue(made.button.isUserInteractionEnabled)
    made.leave()
    XCTAssertFalse(made.button.isUserInteractionEnabled)
    XCTAssertEqual(made.button.alpha, 1)
  }

  @MainActor
  private func button(in stage: Stage) -> HeaderButton {
    HeaderButton(in: stage.view, symbols: SymbolShelf(.main), say: { _ in })
  }

  private func item(_ states: [ElementState]) -> HeaderItem {
    HeaderItem(
      spot: "trailing",
      frame: Frame(left: 346, top: 68, width: 44, height: 44),
      id: "open-files-code",
      label: "Files sidebar",
      marks: [HeaderMark(symbol: "SidebarToggleRight", share: 1)],
      states: states
    )
  }
}
