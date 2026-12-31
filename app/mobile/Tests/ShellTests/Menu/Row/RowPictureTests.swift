import UIKit
import XCTest

@testable import Crowbar

final class RowPictureTests: XCTestCase {
  @MainActor
  func testARowOutsideAWindowHasNoPicture() throws {
    XCTAssertNil(RowPicture(of: try row(), in: UIView()))
  }

  @MainActor
  func testThePictureIsDrawnOnceAndShrinksOnlyIntoSomethingSmaller() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let row = try row()
    let picture = try XCTUnwrap(RowPicture(of: row, in: stage.view))
    let whole = row.frame.rect
    let indented = whole.insetBy(dx: 9, dy: 0)
    let half = whole.insetBy(dx: whole.width / 4, dy: whole.height / 4)
    let cases: [(CGRect?, CGFloat)] = [(nil, 1), (indented, 1), (half, 0.5)]
    for (frame, share) in cases {
      let preview = picture.preview(in: stage.view, onto: frame)
      XCTAssertIdentical((preview.view as? UIImageView)?.image, picture.image)
      XCTAssertEqual(preview.target.transform.a, share, accuracy: 0.01)
      XCTAssertEqual(preview.target.center.x, (frame ?? whole).midX, accuracy: 0.01)
      XCTAssertEqual(preview.target.center.y, (frame ?? whole).midY, accuracy: 0.01)
    }
  }

  @MainActor
  private func row() throws -> HeldRow {
    let reply: RowReply = try Contract.read("requests", "row")
    return try XCTUnwrap(reply.row)
  }
}
