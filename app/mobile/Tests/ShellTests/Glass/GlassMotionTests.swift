import UIKit
import XCTest

@testable import Crowbar

final class GlassMotionTests: XCTestCase {
  @MainActor
  func testAChangeIsMadeAtOnceAndItsEndIsTold() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let ended = expectation(description: "the motion ends")
    GlassMotion.play {
      stage.view.alpha = 0
    } after: {
      ended.fulfill()
    }
    XCTAssertEqual(stage.view.alpha, 0)
    wait(for: [ended], timeout: 5)
  }
}
