import SwiftUI
import XCTest

@testable import Crowbar

final class SheetViewTests: XCTestCase {
  private static let width: CGFloat = 400
  private static let heights: [CGFloat] = [480, 800]
  private static let edge: CGFloat = 2
  private static let closeEnough: CGFloat = 0.02

  @MainActor
  func testEverySheetWearsTheColourOfItsSpaceAtEachHeight() throws {
    let look = Look()
    let request: LookRequest = try Contract.read("requests", "look")
    look.follow(request, on: UIWindow())
    let kinds = ["models", "add", "settings", "theme", "places"]
    let cases = kinds.flatMap { kind in Self.heights.map { (kind, $0) } }
    for (kind, height) in cases {
      let sheet = host(try Contract.read("sheets", kind), look: look, height: height)
      assertSame(try ground(of: sheet), request.colors.surface, "\(kind) at \(height)")
    }
  }

  private func assertSame(
    _ seen: [CGFloat],
    _ worn: Tint,
    _ sheet: String
  ) {
    let wanted = [worn.red, worn.green, worn.blue]
    XCTAssertEqual(seen.count, wanted.count, sheet)
    for (seen, wanted) in zip(seen, wanted) {
      XCTAssertEqual(seen, wanted, accuracy: Self.closeEnough, sheet)
    }
  }

  @MainActor
  private func host(
    _ content: SheetContent,
    look: Look,
    height: CGFloat
  ) -> UIWindow {
    let model = SheetModel(content, say: { _ in }, pick: { _ in }, close: {})
    let view = SheetView(model: model, art: SheetArt(look: look, symbols: SymbolShelf(.main)))
    let window = UIWindow(frame: CGRect(x: 0, y: 0, width: Self.width, height: height))
    window.rootViewController = UIHostingController(rootView: view)
    window.isHidden = false
    window.layoutIfNeeded()
    return window
  }

  @MainActor
  private func ground(of window: UIWindow) throws -> [CGFloat] {
    let format = UIGraphicsImageRendererFormat()
    format.scale = 1
    format.preferredRange = .standard
    let pixel = CGRect(x: Self.edge, y: window.bounds.midY, width: 1, height: 1)
    let picture = UIGraphicsImageRenderer(bounds: pixel, format: format)
      .image { _ in window.drawHierarchy(in: window.bounds, afterScreenUpdates: true) }
    let drawn = try XCTUnwrap(picture.cgImage)
    let data = try XCTUnwrap(drawn.dataProvider?.data as Data?)
    let parts = data.prefix(3).map { CGFloat($0) / CGFloat(UInt8.max) }
    return drawn.bitmapInfo.contains(.byteOrder32Little) ? parts.reversed() : parts
  }
}
