import UIKit
import XCTest

@testable import Crowbar

final class HeaderButtonTests: XCTestCase {
  private struct Case {
    let states: [ElementState]
    let isSelected: Bool
    let isEnabled: Bool
  }

  @MainActor
  func testAChosenButtonStaysGlassAndOnlyItsSymbolIsLit() {
    let stage = Stage.lit()
    let made = button(in: stage)
    let accent = stage.window.tintColor
    let cases = [
      Case(states: [], isSelected: false, isEnabled: true),
      Case(states: [.selected], isSelected: true, isEnabled: true),
      Case(states: [.disabled], isSelected: false, isEnabled: false),
    ]
    for item in cases {
      made.show(self.item(item.states))
      let symbol = made.button.subviews.compactMap { $0 as? UIImageView }.last
      XCTAssertFalse(made.button.isSelected)
      XCTAssertEqual(made.button.accessibilityTraits.contains(.selected), item.isSelected)
      XCTAssertTrue(made.button.accessibilityTraits.contains(.button))
      XCTAssertEqual(symbol?.tintColor == accent, item.isSelected)
      XCTAssertEqual(made.button.isEnabled, item.isEnabled)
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
    stage.window.tintColor = .systemGreen
    stage.view.tintColor = .label
    return HeaderButton(in: stage.view, symbols: SymbolShelf(.main), say: { _ in })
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
