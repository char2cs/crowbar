import UIKit
import XCTest

@testable import Crowbar

final class RunningMotionTests: XCTestCase {
  @MainActor
  func testItIsAFadeExactlyWhenThePersonAskedForReducedMotion() {
    let reduced = UIAccessibility.isReduceMotionEnabled
    XCTAssertEqual(RunningMotion.chosen(), reduced ? .fade : .spring)
  }
}
