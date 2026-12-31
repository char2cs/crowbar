import UIKit
import XCTest

@testable import Crowbar

final class RowPictureTests: XCTestCase {
  @MainActor
  func testAViewOutsideAWindowIsNeitherDrawnNorPreviewed() throws {
    let row = try row()
    XCTAssertNil(RowPicture.render(row, in: UIView()))
    XCTAssertNil(RowPicture(row: row, image: nil).preview(in: UIView()))
    XCTAssertNil(RowPicture(row: row, image: UIImage()).preview(in: UIView()))
  }

  @MainActor
  func testAPictureShrinksOnlyIntoSomethingSmaller() throws {
    let stage = Stage.lit()
    let row = try row()
    let image = UIImage()
    let picture = RowPicture(row: row, image: image)
    let whole = row.frame.rect
    let indented = whole.insetBy(dx: 9, dy: 0)
    let half = whole.insetBy(dx: whole.width / 4, dy: whole.height / 4)
    let cases: [(CGRect, CGFloat)] = [(whole, 1), (indented, 1), (half, 0.5)]
    for (frame, share) in cases {
      let preview = try XCTUnwrap(picture.preview(in: stage.view, onto: frame))
      XCTAssertIdentical((preview.view as? UIImageView)?.image, image)
      XCTAssertEqual(preview.target.transform.a, share, accuracy: 0.01)
      XCTAssertEqual(preview.target.center.x, frame.midX, accuracy: 0.01)
      XCTAssertEqual(preview.target.center.y, frame.midY, accuracy: 0.01)
    }
  }

  @MainActor
  func testWithoutAPictureTheRowIsCutOutOfTheViewAndFadesAway() throws {
    let stage = Stage.lit()
    let row = try row()
    let picture = RowPicture(row: row, image: nil)
    let lifted = try XCTUnwrap(picture.preview(in: stage.view))
    XCTAssertIdentical(lifted.view, stage.view)
    XCTAssertEqual(lifted.parameters.visiblePath?.bounds, row.frame.rect)
    XCTAssertNil(picture.preview(in: stage.view, onto: row.frame.rect))
  }

  @MainActor
  private func row() throws -> HeldRow {
    let reply: RowReply = try Contract.read("requests", "row")
    return try XCTUnwrap(reply.row)
  }
}
