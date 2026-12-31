import UIKit
import XCTest

@testable import Crowbar

final class KeyboardRoomTests: XCTestCase {
  @MainActor
  func testTheRoomIsWhatTheGuideCoversAndTakesNoTouch() {
    let host = Stage.lit().view
    let hand = HandGuide(in: host)
    let room = KeyboardRoom(in: host, from: hand.guide)
    var heights: [CGFloat] = []
    room.changed = { [weak room] in heights.append(room?.bounds.height ?? 0) }
    for covered: CGFloat in [336, 55, 0] {
      hand.cover(covered)
      XCTAssertEqual(heights.last, covered)
    }
    XCTAssertFalse(room.isUserInteractionEnabled)
  }
}
