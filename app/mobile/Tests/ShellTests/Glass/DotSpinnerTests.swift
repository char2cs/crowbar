import UIKit
import XCTest

@testable import Crowbar

final class DotSpinnerTests: XCTestCase {
  @MainActor
  func testItTurnsOnlyBetweenTurnAndRest() {
    let spinner = DotSpinner(DotStrip(in: .main))
    XCTAssertFalse(spinner.isTurning)
    spinner.turn()
    XCTAssertEqual(spinner.isTurning, !UIAccessibility.isReduceMotionEnabled)
    spinner.rest()
    XCTAssertFalse(spinner.isTurning)
  }

  @MainActor
  func testTheStripFillsItsPlaceInTheColorOfTheText() throws {
    let spinner = DotSpinner(DotStrip(in: .main))
    spinner.tintColor = .systemGreen
    spinner.ink = .systemOrange
    spinner.frame = CGRect(x: 0, y: 0, width: 15, height: 15)
    spinner.layoutIfNeeded()
    let first = try XCTUnwrap(spinner.layer.sublayers?.first)
    XCTAssertEqual(first.frame.width, 2, accuracy: 0.01)
    XCTAssertEqual(first.backgroundColor, UIColor.systemOrange.cgColor)
  }

  @MainActor
  func testItNeverTakesTheColorOfTheButtonsByItself() throws {
    let spinner = DotSpinner(DotStrip(in: .main))
    spinner.tintColor = .systemGreen
    let first = try XCTUnwrap(spinner.layer.sublayers?.first)
    XCTAssertEqual(first.backgroundColor, UIColor.label.cgColor)
  }
}
