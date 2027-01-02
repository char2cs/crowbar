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
    let motion = CardSpring.run(on: view, push: 0) { view.frame.size.height = 40 }
    XCTAssertEqual(view.frame.height, 40)
    XCTAssertEqual(motion?.state, .active)
    motion?.stopAnimation(true)
  }
}
