import UIKit
import XCTest

@testable import Crowbar

final class CardGroundTests: XCTestCase {
  @MainActor
  func testTheSecondGroundComesOverTheFirstAsFarAsTheSwipeHasAndTheVeilLiesOnBoth() throws {
    let sent: RunningGround = try Contract.read("requests", "runningGround")
    let ground = CardGround(frame: CGRect(x: 0, y: 0, width: 402, height: 874))
    ground.show(sent)
    let veil = Tint(red: 1, green: 1, blue: 1, alpha: 0.5)
    ground.weigh(come: 0.25, veil: veil)
    ground.layoutIfNeeded()
    XCTAssertEqual(ground.below.alpha, 1)
    XCTAssertEqual(ground.above.alpha, 0.25, accuracy: 0.001)
    XCTAssertEqual(ground.below.grain.alpha, 0.5 * 0.75, accuracy: 0.001)
    XCTAssertEqual(ground.veil.backgroundColor, veil.ink)
    XCTAssertEqual(ground.veil.frame, ground.bounds)
    XCTAssertEqual(ground.subviews, [ground.below, ground.above, ground.veil])
  }
}
