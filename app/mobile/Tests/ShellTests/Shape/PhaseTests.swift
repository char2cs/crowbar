import UIKit
import XCTest

@testable import Crowbar

final class PhaseTests: XCTestCase {
  func testOnlyAGestureUnderWayHasAPhase() {
    let cases: [(UIGestureRecognizer.State, Phase?)] = [
      (.possible, nil),
      (.began, .began),
      (.changed, .moved),
      (.ended, .ended),
      (.cancelled, .cancelled),
      (.failed, nil),
    ]
    for (state, phase) in cases {
      XCTAssertEqual(Phase(state), phase)
    }
  }
}
