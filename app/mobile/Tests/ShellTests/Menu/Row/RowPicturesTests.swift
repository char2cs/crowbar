import UIKit
import XCTest

@testable import Crowbar

final class RowPicturesTests: XCTestCase {
  @MainActor
  func testTheMenuAndTheCarryShareOnePictureUntilTheRowIsHeldAgain() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let reply: RowReply = try Contract.read("requests", "row")
    let row = try XCTUnwrap(reply.row)
    let pictures = RowPictures()
    let lifted = try XCTUnwrap(pictures.picture(of: row, in: stage.view))
    XCTAssertIdentical(pictures.picture(of: row, in: stage.view)?.image, lifted.image)
    pictures.draw(row, in: stage.view)
    XCTAssertNotIdentical(pictures.picture(of: row, in: stage.view)?.image, lifted.image)
  }
}
