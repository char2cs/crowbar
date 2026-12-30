import XCTest

@testable import Crowbar

final class PartRoleTests: XCTestCase {
  func testTheRolesAreThoseOfTheContract() throws {
    XCTAssertEqual(Set(PartRole.allCases.map(\.rawValue)), try Contract.names("roles"))
  }
}
