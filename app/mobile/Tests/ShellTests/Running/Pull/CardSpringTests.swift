import UIKit
import XCTest

@testable import Crowbar

final class CardSpringTests: XCTestCase {
  @MainActor
  func testASpringHasTheChangeStandingAtOnce() {
    let view = UIView()
    CardSpring.settle { view.frame.size.height = 40 }
    XCTAssertEqual(view.frame.height, 40)
  }

  @MainActor
  func testFadedTheOldPictureLeavesAboveTheNewOneAndNothingMoves() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let view = UIView(frame: CGRect(x: 0, y: 0, width: 100, height: 100))
    view.backgroundColor = .red
    let part = UIView()
    view.addSubview(part)
    stage.view.addSubview(view)
    CATransaction.flush()
    CardSpring.fade(on: view) {
      part.frame = CGRect(x: 0, y: 30, width: 10, height: 10)
    }
    XCTAssertEqual(part.frame.minY, 30)
    XCTAssertFalse(part.layer.animationKeys()?.contains("position") ?? false)
    XCTAssertEqual(stage.view.subviews.count, 2)
    XCTAssertEqual(stage.view.subviews.last?.isUserInteractionEnabled, false)
  }
}
