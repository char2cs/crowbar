import UIKit
import XCTest

@testable import Crowbar

final class CardShadowTests: XCTestCase {
  @MainActor
  func testItStretchesBetweenItsCornersAndTheShadowsReach() {
    let cases: [CGFloat] = [42, 52]
    for corner in cases {
      let picture = CardShadow.picture(corner: corner)
      let held = CardShadow.reach + corner
      XCTAssertEqual(picture.size, CGSize(width: held * 2 + 1, height: held * 2 + 1))
      let caps = UIEdgeInsets(top: held, left: held, bottom: held, right: held)
      XCTAssertEqual(picture.capInsets, caps)
    }
  }

  @MainActor
  func testNoDarkLineIsLeftAlongTheEdgeOfItsCorner() throws {
    let drawn = CardShadow.picture(corner: 42)
    let picture = try XCTUnwrap(drawn.cgImage)
    let scale = drawn.scale
    for along in stride(from: CGFloat(50), through: 72, by: 1 / scale) {
      XCTAssertLessThan(try alpha(of: picture, at: Int(along * scale)), 40, "\(along)")
    }
  }

  private func alpha(
    of picture: CGImage,
    at diagonal: Int
  ) throws -> UInt8 {
    var pixel = [UInt8](repeating: 0, count: 4)
    let context = try XCTUnwrap(
      CGContext(
        data: &pixel,
        width: 1,
        height: 1,
        bitsPerComponent: 8,
        bytesPerRow: 4,
        space: CGColorSpaceCreateDeviceRGB(),
        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
      )
    )
    let dot = CGRect(x: diagonal, y: diagonal, width: 1, height: 1)
    let single = try XCTUnwrap(picture.cropping(to: dot))
    context.draw(single, in: CGRect(x: 0, y: 0, width: 1, height: 1))
    return pixel[3]
  }
}
