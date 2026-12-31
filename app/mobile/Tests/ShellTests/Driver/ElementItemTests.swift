import UIKit
import XCTest

@testable import Crowbar

final class ElementItemTests: XCTestCase {
  @MainActor
  func testAnElementGetsEverythingRustSaysOfIt() throws {
    let list: ElementList = try Contract.read("requests", "elements")
    let item = try XCTUnwrap(list.items.first)
    let element = UIAccessibilityElement(accessibilityContainer: UIView())
    item.dress(element)
    XCTAssertEqual(element.accessibilityIdentifier, "thread-1")
    XCTAssertEqual(element.accessibilityLabel, "Fix the login")
    XCTAssertEqual(element.accessibilityValue, "Working")
    XCTAssertEqual(element.accessibilityTraits, [.button, .selected])
    let frame = CGRect(x: 16, y: 240, width: 370, height: 44)
    XCTAssertEqual(element.accessibilityFrameInContainerSpace, frame)
  }

  @MainActor
  func testAnElementTellsWhetherItIsOpenAndForgetsItAgain() {
    let element = UIAccessibilityElement(accessibilityContainer: UIView())
    let cases: [([ElementState], UIAccessibility.ExpandedStatus)] = [
      ([.expanded], .expanded), ([.selected, .collapsed], .collapsed), ([], .unsupported),
    ]
    for (states, status) in cases {
      let item = ElementItem(
        id: "one",
        frame: Frame(left: 0, top: 0, width: 1, height: 1),
        label: "src",
        role: .button,
        value: "Folder",
        states: states
      )
      item.dress(element)
      XCTAssertEqual(element.accessibilityExpandedStatus, status)
    }
  }
}
