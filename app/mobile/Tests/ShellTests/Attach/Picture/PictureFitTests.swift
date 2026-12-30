import UIKit
import XCTest

@testable import Crowbar

final class PictureFitTests: XCTestCase {
  private static let size = CGSize(width: 600, height: 300)
  private static let tile = 6

  func testAPictureThatIsTooLargeIsDrawnSmallerAndKeepsItsShape() throws {
    let image = busyImage()
    let whole = try PictureFit(maxBytes: .max).jpeg(image)
    let cases = [(whole.count, true), (whole.count - 1, false), (whole.count / 4, false)]
    for (maxBytes, isWhole) in cases {
      let data = try PictureFit(maxBytes: maxBytes).jpeg(image)
      let drawn = try XCTUnwrap(UIImage(data: data)).size
      XCTAssertLessThanOrEqual(data.count, maxBytes)
      XCTAssertEqual(drawn == Self.size, isWhole)
      XCTAssertEqual(drawn.width / 2, drawn.height, accuracy: 1)
    }
  }

  func testAPictureThatCanNeverFitIsRefused() {
    XCTAssertThrowsError(try PictureFit(maxBytes: 0).jpeg(busyImage()))
  }

  private func busyImage() -> UIImage {
    let format = UIGraphicsImageRendererFormat()
    format.scale = 1
    let size = Self.size
    let places = Int(size.width * size.height) / (Self.tile * Self.tile)
    return UIGraphicsImageRenderer(size: size, format: format)
      .image { paper in
        for place in 0..<places { paint(place, on: paper) }
      }
  }

  private func paint(
    _ place: Int,
    on paper: UIGraphicsImageRendererContext
  ) {
    let (columns, tile) = (Int(Self.size.width) / Self.tile, Self.tile)
    let (column, row) = (place % columns, place / columns)
    UIColor(white: CGFloat(place * place % 11) / 10, alpha: 1).setFill()
    paper.fill(CGRect(x: column * tile, y: row * tile, width: tile, height: tile))
  }
}
