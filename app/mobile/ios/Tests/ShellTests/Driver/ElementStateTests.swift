import UIKit
import XCTest

@testable import Crowbar

final class ElementStateTests: XCTestCase {
  func testTheStatesAreThoseOfTheContractAndEachHasItsTrait() throws {
    let cases: [(ElementState, UIAccessibilityTraits)] = [
      (.selected, .selected), (.disabled, .notEnabled),
    ]
    for (state, trait) in cases {
      XCTAssertEqual(state.trait, trait)
    }
    XCTAssertEqual(Set(cases.map(\.0.rawValue)), try Contract.names("elementStates"))
  }
}
