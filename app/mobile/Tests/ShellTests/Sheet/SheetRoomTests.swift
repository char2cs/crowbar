import UIKit
import XCTest

@testable import Crowbar

final class SheetRoomTests: XCTestCase {
  private struct Case {
    let needed: CGFloat
    let height: CGFloat
  }

  @MainActor
  func testTheHalfHeightFitsWhatTheSheetNeedsAndNeverLeavesTheScreen() {
    let cases = [
      Case(needed: 0, height: 400), Case(needed: 380, height: 400),
      Case(needed: 460.2, height: 461), Case(needed: 1200, height: 800),
    ]
    let room = SheetRoom()
    for item in cases {
      room.need(item.needed)
      XCTAssertEqual(room.height(over: 400, most: 800), item.height)
    }
  }
}
