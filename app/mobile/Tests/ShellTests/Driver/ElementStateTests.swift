import UIKit
import XCTest

@testable import Crowbar

final class ElementStateTests: XCTestCase {
  private struct Case {
    let state: ElementState
    let trait: UIAccessibilityTraits
    let expansion: UIAccessibility.ExpandedStatus?
  }

  func testTheStatesAreThoseOfTheContractAndEachHasItsTrait() throws {
    let cases = [
      Case(state: .selected, trait: .selected, expansion: nil),
      Case(state: .disabled, trait: .notEnabled, expansion: nil),
      Case(state: .expanded, trait: [], expansion: .expanded),
      Case(state: .collapsed, trait: [], expansion: .collapsed),
    ]
    for item in cases {
      XCTAssertEqual(item.state.trait, item.trait)
      XCTAssertEqual(item.state.expansion, item.expansion)
    }
    XCTAssertEqual(Set(cases.map(\.state.rawValue)), try Contract.names("elementStates"))
  }
}
