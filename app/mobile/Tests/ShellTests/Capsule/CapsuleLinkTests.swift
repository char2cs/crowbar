import XCTest

@testable import Crowbar

final class CapsuleLinkTests: XCTestCase {
  func testTheLinksAreThoseOfTheContract() throws {
    let names = Set(CapsuleLink.allCases.map(\.rawValue))
    XCTAssertEqual(names, try Contract.names("links"))
  }
}
