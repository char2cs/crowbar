import UIKit
import XCTest

@testable import Crowbar

final class ModifierTests: XCTestCase {
  func testTheModifiersAreThoseOfTheContractAndEachIsItsOwnKey() throws {
    let cases: [(Modifier, UIKeyModifierFlags)] = [
      (.command, .command), (.shift, .shift), (.option, .alternate), (.control, .control),
    ]
    for (modifier, flag) in cases {
      XCTAssertEqual(modifier.flag, flag)
    }
    XCTAssertEqual(Set(cases.map(\.0.rawValue)), try Contract.names("modifiers"))
  }
}
