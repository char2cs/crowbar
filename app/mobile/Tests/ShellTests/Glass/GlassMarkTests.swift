import UIKit
import XCTest

@testable import Crowbar

final class GlassMarkTests: XCTestCase {
  @MainActor
  func testItIsEitherASpinnerThatTurnsOrADotAtRest() {
    let mark = GlassMark(DotStrip(in: .main))
    mark.turn()
    XCTAssertEqual([mark.spinner.alpha, mark.dot.alpha], [1, 0])
    XCTAssertEqual(mark.spinner.isTurning, !UIAccessibility.isReduceMotionEnabled)
    mark.light(.systemGreen)
    XCTAssertEqual([mark.spinner.alpha, mark.dot.alpha], [0, 1])
    XCTAssertEqual(mark.dot.backgroundColor, .systemGreen)
    XCTAssertFalse(mark.spinner.isTurning)
    mark.turn()
    XCTAssertEqual([mark.spinner.alpha, mark.dot.alpha], [1, 0])
  }
}
