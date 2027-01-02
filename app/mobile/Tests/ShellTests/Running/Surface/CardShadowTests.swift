import UIKit
import XCTest

@testable import Crowbar

final class CardShadowTests: XCTestCase {
  @MainActor
  func testItStretchesBetweenItsCornersAndTheShadowsReach() {
    let picture = CardShadow.picture()
    let held = CardShadow.reach + CardShape.corner
    XCTAssertEqual(picture.size, CGSize(width: held * 2 + 1, height: held * 2 + 1))
    let caps = UIEdgeInsets(top: held, left: held, bottom: held, right: held)
    XCTAssertEqual(picture.capInsets, caps)
  }
}
