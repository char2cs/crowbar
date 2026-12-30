import XCTest

@testable import Crowbar

final class AddSourceTests: XCTestCase {
  func testWhatASourceOpensIsThatOfTheContract() throws {
    let names = Set(AddSource.Opens.allCases.map(\.rawValue))
    XCTAssertEqual(names, try Contract.names("opens"))
  }
}
