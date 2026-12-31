import XCTest

@testable import Crowbar

final class ShareRequestTests: XCTestCase {
  func testTheCopyOnThisPhoneIsShared() {
    let anchor = Frame(left: 0, top: 0, width: 1, height: 1)
    let request = ShareRequest(path: "/tmp/plan.pdf", anchor: anchor)
    XCTAssertTrue(request.file.isFileURL)
    XCTAssertEqual(request.file.lastPathComponent, "plan.pdf")
  }
}
