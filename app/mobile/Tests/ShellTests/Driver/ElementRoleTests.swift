import UIKit
import XCTest

@testable import Crowbar

final class ElementRoleTests: XCTestCase {
  func testTheRolesAreThoseOfTheContractAndEachHasItsTrait() throws {
    let cases: [(ElementRole, UIAccessibilityTraits)] = [
      (.button, .button),
      (.tab, .button),
      (.heading, .header),
      (.text, .staticText),
      (.field, []),
      (.search, .searchField),
      (.image, .image),
    ]
    for (role, trait) in cases {
      XCTAssertEqual(role.trait, trait)
      XCTAssertEqual(role.hint != nil, role == .field)
    }
    XCTAssertEqual(Set(cases.map(\.0.rawValue)), try Contract.names("elementRoles"))
  }
}
