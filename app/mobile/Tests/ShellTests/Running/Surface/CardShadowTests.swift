import UIKit
import XCTest

@testable import Crowbar

final class CardShadowTests: XCTestCase {
  @MainActor
  func testItStretchesBetweenItsCornersAndTheShadowsReach() {
    let cases: [(CGFloat, CGFloat, CGFloat)] = [(42, 300, 65), (52, 300, 80), (52, 90, 45)]
    for (corner, height, curve) in cases {
      let extent = CardShadow.extent(of: corner, within: height)
      XCTAssertEqual(extent, curve, "\(corner) \(height)")
      let picture = CardShadow.picture(corner: corner, extent: extent)
      let held = CardShadow.reach + extent
      XCTAssertEqual(picture.size, CGSize(width: held * 2 + 1, height: held * 2 + 1))
      let caps = UIEdgeInsets(top: held, left: held, bottom: held, right: held)
      XCTAssertEqual(picture.capInsets, caps)
    }
  }

  @MainActor
  func testNoDarkStepIsLeftWhereTheCardsOwnCornerRuns() throws {
    let cases: [CGFloat] = [42, 52]
    for corner in cases { try requireSoft(corner) }
  }

  @MainActor
  private func requireSoft(_ corner: CGFloat) throws {
    let extent = CardShadow.extent(of: corner, within: 400)
    let drawn = CardShadow.picture(corner: corner, extent: extent)
    let picture = try XCTUnwrap(drawn.cgImage)
    let reach = CardShadow.reach
    let side = extent * 2 + 1
    let card = CardShadow.outline(CGRect(x: reach, y: reach, width: side, height: side), corner)
    let edge = try XCTUnwrap(
      stride(from: reach, through: reach + extent, by: 1 / drawn.scale)
        .first { card.contains(CGPoint(x: $0, y: $0)) }
    )
    for along in stride(from: edge - 4, through: edge + 4, by: 1 / drawn.scale) {
      let found = try alpha(of: picture, at: CGPoint(x: along, y: along), scale: drawn.scale)
      XCTAssertLessThan(found, 40, "\(corner) \(along)")
    }
    let within = CGPoint(x: edge + 4, y: edge + 4)
    XCTAssertEqual(try alpha(of: picture, at: within, scale: drawn.scale), 0, "\(corner)")
    let under = CGPoint(x: reach + extent, y: reach + side + 4)
    XCTAssertGreaterThan(try alpha(of: picture, at: under, scale: drawn.scale), 10, "\(corner)")
  }

  private func alpha(
    of picture: CGImage,
    at point: CGPoint,
    scale: CGFloat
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
    let dot = CGRect(x: Int(point.x * scale), y: Int(point.y * scale), width: 1, height: 1)
    let single = try XCTUnwrap(picture.cropping(to: dot))
    context.draw(single, in: CGRect(x: 0, y: 0, width: 1, height: 1))
    return pixel[3]
  }
}
