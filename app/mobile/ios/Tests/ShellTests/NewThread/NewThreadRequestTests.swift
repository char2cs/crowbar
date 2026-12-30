import XCTest

@testable import Crowbar

final class NewThreadRequestTests: XCTestCase {
  func testThePlaceAndTheWordsAreThoseThatRustSends() throws {
    let request: NewThreadRequest = try Contract.read("requests", "newThread")
    XCTAssertEqual(request.title, "New thread")
    XCTAssertEqual(request.frame.rect, CGRect(x: 328, y: 780, width: 50, height: 50))
  }
}
