import UIKit
import XCTest

@testable import Crowbar

final class RunningMotionTests: XCTestCase {
  @MainActor
  func testThePersonsSettingChoosesTheMotion() {
    let motions: [Bool: RunningMotion] = [true: .fade, false: .spring]
    XCTAssertEqual(RunningMotion.chosen(), motions[UIAccessibility.isReduceMotionEnabled])
  }
}
