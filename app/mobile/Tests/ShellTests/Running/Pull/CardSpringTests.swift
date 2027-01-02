import UIKit
import XCTest

@testable import Crowbar

final class CardSpringTests: XCTestCase {
  @MainActor
  func testTheChangeStandsAtOnceAndASpringCarriesItThere() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let view = UIView()
    stage.view.addSubview(view)
    let motion = CardSpring.run(on: view, push: 0, motion: .spring) { view.frame.size.height = 40 }
    XCTAssertEqual(view.frame.height, 40)
    XCTAssertEqual(motion?.state, .active)
    motion?.stopAnimation(true)
  }

  @MainActor
  func testWithReducedMotionTheChangeFadesInAndNothingMoves() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let view = UIView()
    let part = UIView()
    view.addSubview(part)
    stage.view.addSubview(view)
    let motion = CardSpring.run(on: view, push: 0, motion: .fade) {
      part.frame = CGRect(x: 0, y: 30, width: 10, height: 10)
    }
    XCTAssertNil(motion)
    XCTAssertEqual(part.frame.minY, 30)
    XCTAssertFalse(part.layer.animationKeys()?.contains("position") ?? false)
  }
}
