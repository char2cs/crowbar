import UIKit
import XCTest

@testable import Crowbar

final class DotSpinnerTests: XCTestCase {
  private struct Turn {
    let seconds: TimeInterval
    let duration: Double
    let offset: TimeInterval
  }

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
    let cases = [
      Turn(seconds: 0, duration: 0.9, offset: 0),
      Turn(seconds: 1, duration: 0.9, offset: 0.1),
      Turn(seconds: 86_400.45, duration: 0.9, offset: 0.45),
      Turn(seconds: 5, duration: 0, offset: 0),
    ]
    for turn in cases {
      let found = DotSpinner.offset(at: turn.seconds, over: turn.duration)
      XCTAssertEqual(found, turn.offset, accuracy: 0.001, "\(turn)")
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
