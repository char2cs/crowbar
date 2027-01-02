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
  func testItWearsThePatternOfItsRowAndKeepsItsColor() throws {
    let spinner = DotSpinner(nil)
    spinner.ink = .systemOrange
    let cases = try ["comet", "dot-dot-dot", "comet"]
      .map {
        ($0, try XCTUnwrap(DotStrip(in: .main, named: $0)).dots.count)
      }
    for (pattern, dots) in cases {
      spinner.wear(pattern)
      XCTAssertEqual(spinner.pattern, pattern)
      XCTAssertEqual(spinner.layer.sublayers?.count, dots, pattern)
      XCTAssertEqual(spinner.layer.sublayers?.first?.backgroundColor, UIColor.systemOrange.cgColor)
    }
  }

  @MainActor
  func testItsFramesAreThoseOfTheTimeOfDayAsInTheTree() {
    let cases: [(TimeInterval, Double, TimeInterval)] = [
      (0, 0.9, 0), (1.0, 0.9, 0.1), (86_400.45, 0.9, 0.45), (5, 0, 0),
    ]
    for (seconds, duration, offset) in cases {
      let found = DotSpinner.offset(at: seconds, over: duration)
      XCTAssertEqual(found, offset, accuracy: 0.001, "\(seconds) \(duration)")
    }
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
