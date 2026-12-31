import UIKit
import XCTest

@testable import Crowbar

final class RowPictureTests: XCTestCase {
  @MainActor
  func testARowOutsideAWindowHasNoPicture() throws {
    let reply: RowReply = try Contract.read("requests", "row")
    let picture = RowPicture(row: try XCTUnwrap(reply.row))
    XCTAssertNil(picture.preview(in: UIView()))
  }
}
