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
  func testTheStripFillsItsPlaceInTheColorOfTheTextAndNeverInTheOneOfTheButtons() throws {
    let cases: [(ink: UIColor?, seen: UIColor)] = [
      (nil, .label),
      (.systemOrange, .systemOrange),
    ]
    for item in cases {
      let spinner = DotSpinner(DotStrip(in: .main))
      spinner.tintColor = .systemGreen
      item.ink.map { spinner.ink = $0 }
      spinner.frame = CGRect(x: 0, y: 0, width: 15, height: 15)
      spinner.layoutIfNeeded()
      let first = try XCTUnwrap(spinner.layer.sublayers?.first)
      XCTAssertEqual(first.frame.width, 2, accuracy: 0.01)
      XCTAssertEqual(first.backgroundColor, item.seen.cgColor)
    }
  }
}
