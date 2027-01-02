import UIKit
import XCTest

@testable import Crowbar

final class CardApronTests: XCTestCase {
  @MainActor
  func testThePageIsUntouchedAboveTheCardAndGoneFromItsMiddleDown() {
    let apron = CardApron(frame: CGRect(x: 0, y: 0, width: 400, height: 800))
    apron.layoutIfNeeded()
    XCTAssertEqual(apron.ground.frame, apron.bounds)
    XCTAssertFalse(apron.isUserInteractionEnabled)
    XCTAssertTrue(apron.layer.mask === apron.fade)
    let cases: [(CGFloat, CGFloat, [Double])] = [
      (600, 700, [0.75, 0.875]), (80, 432, [0.1, 0.54]),
    ]
    for (top, middle, places) in cases {
      apron.cover(from: top, to: middle)
      XCTAssertEqual(apron.fade.frame, apron.bounds)
      XCTAssertEqual(apron.fade.locations?.map(\.doubleValue), places, "\(top)")
    }
  }
}
