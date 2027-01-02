import UIKit
import XCTest

@testable import Crowbar

final class CardCutTests: XCTestCase {
  private static let screen = Frame(left: 0, top: 0, width: 402, height: 874)
  private static let slid = Frame(left: 88, top: 0, width: 402, height: 874)
  private static let shown = Frame(left: 88, top: 0, width: 314, height: 874)

  @MainActor
  func testAPageThatFillsTheScreenCutsNothing() {
    XCTAssertNil(CardCut.mask(for: place(Self.screen, Self.screen, [0, 0])))
  }

  @MainActor
  func testItIsCutWithThePagesOwnRoundCorners() throws {
    let cut = CardCut.mask(for: place(Self.slid, Self.shown, [52, 52]))
    let path = try XCTUnwrap((cut as? CAShapeLayer)?.path)
    let cases: [(CGPoint, Bool)] = [
      (CGPoint(x: 92, y: 870), false), (CGPoint(x: 120, y: 840), true),
      (CGPoint(x: 60, y: 800), false), (CGPoint(x: 400, y: 800), true),
      (CGPoint(x: 410, y: 800), false),
    ]
    for (point, isKept) in cases {
      XCTAssertEqual(path.contains(point), isKept, "\(point)")
    }
  }

  private func place(
    _ page: Frame,
    _ clip: Frame,
    _ round: [Double]
  ) -> RunningPlace {
    RunningPlace(
      page: page,
      clip: clip,
      round: round,
      opacity: 1,
      come: 0,
      veil: Tint(red: 0, green: 0, blue: 0, alpha: 0)
    )
  }
}
