import UIKit
import XCTest

@testable import Crowbar

final class CardSurfaceTests: XCTestCase {
  @MainActor
  func testGlassFillsItAndTheGroundOnItTurnsSolidAsItRises() {
    let surface = CardSurface(frame: .zero)
    surface.frame = CGRect(x: 10, y: 100, width: 380, height: 300)
    surface.layoutIfNeeded()
    XCTAssertTrue(surface.glass.effect is UIGlassEffect)
    XCTAssertEqual(surface.glass.frame, surface.bounds)
    XCTAssertTrue(surface.shadow.frame.contains(surface.bounds))
    XCTAssertEqual(surface.accessibilityLabel, "Working")
    XCTAssertEqual(surface.accessibilityIdentifier, "running")
    let cases: [(CGFloat, CGFloat)] = [(0, 0.92), (0.5, 0.96), (1, 1), (1.04, 1), (-0.01, 0.92)]
    for (progress, alpha) in cases {
      surface.fill(progress)
      XCTAssertEqual(surface.ground.alpha, alpha, accuracy: 0.001, "\(progress)")
    }
  }

  @MainActor
  func testTheGroundOfAWholePageIsCutToTheShapeOfTheCard() throws {
    let cases: [(CGFloat, [CGPoint])] = [
      (84, [CGPoint(x: 13, y: 713), CGPoint(x: 4, y: 748), CGPoint(x: 200, y: 690)]),
      (408, [CGPoint(x: 13, y: 389), CGPoint(x: 396, y: 600), CGPoint(x: 200, y: 360)]),
    ]
    for (height, outside) in cases { try requireCut(height, outside: outside) }
  }

  @MainActor
  private func requireCut(
    _ height: CGFloat,
    outside: [CGPoint]
  ) throws {
    let page = paged(height)
    for point in outside {
      XCTAssertEqual(try red(of: page, at: point), 0, "\(height) \(point)")
    }
    let inside = CGPoint(x: 200, y: 790 - height * 0.5)
    XCTAssertGreaterThan(try red(of: page, at: inside), 200, "\(height)")
  }

  @MainActor
  private func paged(_ height: CGFloat) -> UIView {
    let surface = CardSurface(frame: CGRect(x: 10, y: 790 - height, width: 380, height: height))
    surface.shadow.isHidden = true
    surface.ground.backgroundColor = .red
    surface.ground.frame = CGRect(x: -10, y: height - 790, width: 402, height: 874)
    let page = UIView(frame: CGRect(x: 0, y: 0, width: 402, height: 874))
    page.addSubview(surface)
    page.layoutIfNeeded()
    return page
  }

  @MainActor
  private func red(
    of view: UIView,
    at point: CGPoint
  ) throws -> UInt8 {
    let format = UIGraphicsImageRendererFormat()
    format.scale = 1
    format.preferredRange = .standard
    let dot = CGSize(width: 1, height: 1)
    let picture = UIGraphicsImageRenderer(size: dot, format: format)
      .image { drawing in
        drawing.cgContext.translateBy(x: -point.x, y: -point.y)
        view.layer.render(in: drawing.cgContext)
      }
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
    context.draw(try XCTUnwrap(picture.cgImage), in: CGRect(origin: .zero, size: dot))
    return pixel[0]
  }

  @MainActor
  func testEveryPartOfItHasTheOneCornerAndNoneMoreThanHalfItsHeight() throws {
    let surface = CardSurface(frame: .zero)
    surface.corner = 52
    let cases: [(CGFloat, CGFloat, CGFloat)] = [(300, 52, 80), (90, 45, 45)]
    for (height, round, curve) in cases {
      surface.frame = CGRect(x: 0, y: 0, width: 380, height: height)
      surface.layoutIfNeeded()
      surface.glass.layoutIfNeeded()
      XCTAssertEqual(surface.edge.layer.cornerRadius, round, "\(height)")
      XCTAssertEqual(surface.glass.effectiveRadius(corner: .topLeft), round, accuracy: 0.5)
      XCTAssertEqual(surface.glass.effectiveRadius(corner: .bottomRight), round, accuracy: 0.5)
      XCTAssertEqual(surface.bed.effectiveRadius(corner: .bottomLeft), round - 1, accuracy: 0.5)
      let drawn = try XCTUnwrap(surface.shadow.image)
      XCTAssertEqual(drawn.capInsets.top, CardShadow.reach + curve, "\(height)")
    }
  }

  @MainActor
  func testInTheDarkItsEdgeIsLit() {
    let surface = CardSurface(frame: CGRect(x: 0, y: 0, width: 380, height: 300))
    let stage = Stage.lit()
    stage.window.isHidden = false
    stage.view.addSubview(surface)
    let cases: [(UIUserInterfaceStyle, CGFloat)] = [(.dark, 0.18), (.light, 0)]
    for (style, lit) in cases {
      surface.overrideUserInterfaceStyle = style
      surface.setNeedsLayout()
      surface.layoutIfNeeded()
      XCTAssertEqual(surface.edge.layer.borderColor?.alpha ?? -1, lit, accuracy: 0.001)
      XCTAssertEqual(surface.edge.layer.cornerRadius, 42)
    }
  }

  @MainActor
  func testTheRimOfTheGlassIsLeftAboveTheGround() {
    let surface = CardSurface(frame: CGRect(x: 0, y: 0, width: 380, height: 300))
    surface.layoutIfNeeded()
    XCTAssertEqual(surface.bed.frame, CGRect(x: 1, y: 1, width: 378, height: 298))
    XCTAssertEqual(surface.bed.bounds.origin, CGPoint(x: 1, y: 1))
    XCTAssertTrue(surface.bed.clipsToBounds)
    XCTAssertTrue(surface.ground.superview === surface.bed)
    surface.frame = .zero
    surface.layoutIfNeeded()
    XCTAssertEqual(surface.bed.frame.size, .zero)
  }
}
