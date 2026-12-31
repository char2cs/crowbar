import UIKit
import XCTest

@testable import Crowbar

final class GlassCardTests: XCTestCase {
  @MainActor
  func testItComesAsGlassAndGoesBackWhereItCameFrom() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = GlassCard(comingFrom: -22)
    stage.view.addSubview(card)
    XCTAssertTrue(card.isHidden)
    card.stand(in: CGRect(x: 20, y: 122, width: 360, height: 44))
    card.come()
    XCTAssertTrue(card.isStanding)
    XCTAssertFalse(card.isHidden)
    XCTAssertTrue(card.effect is UIGlassEffect)
    XCTAssertEqual(card.frame, CGRect(x: 20, y: 122, width: 360, height: 44))
    let gone = expectation(description: "it is gone")
    card.leave { gone.fulfill() }
    XCTAssertFalse(card.isStanding)
    XCTAssertNil(card.effect)
    wait(for: [gone], timeout: 5)
    XCTAssertTrue(card.isHidden)
  }
}
