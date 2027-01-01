import UIKit
import XCTest

@testable import Crowbar

final class RowPicturesTests: XCTestCase {
  @MainActor
  func testTheMenuAndTheCarryShareOnePictureUntilTheRowIsHeldAgain() throws {
    let reply: RowReply = try Contract.read("requests", "row")
    let row = try XCTUnwrap(reply.row)
    let pictures = RowPictures { _, _ in UIImage() }
    let host = UIView()
    let lifted = try XCTUnwrap(pictures.picture(of: row, in: host).image)
    XCTAssertIdentical(pictures.picture(of: row, in: host).image, lifted)
    let again = try XCTUnwrap(pictures.draw(row, in: host).image)
    XCTAssertNotIdentical(again, lifted)
    XCTAssertIdentical(pictures.picture(of: row, in: host).image, again)
  }
}
