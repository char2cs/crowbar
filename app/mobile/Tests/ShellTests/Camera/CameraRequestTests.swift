import XCTest

@testable import Crowbar

final class CameraRequestTests: XCTestCase {
  func testThePlaceTheCornerAndTheInkAreThoseThatRustSends() throws {
    let request: CameraRequest = try Contract.read("requests", "camera")
    XCTAssertEqual(request.frame.rect, CGRect(x: 0, y: 0, width: 402, height: 874))
    XCTAssertEqual(request.target.rect, CGRect(x: 71, y: 280, width: 260, height: 260))
    XCTAssertEqual(request.corner, 44)
    XCTAssertEqual(request.ink, Tint(red: 1, green: 1, blue: 1, alpha: 1))
  }
}
