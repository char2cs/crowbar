import XCTest

@testable import tauri_plugin_crowbar_chrome

final class HapticsTests: XCTestCase {
  func testEveryFeedbackKindFiresWithoutAFeedbackEngine() {
    let kinds = [Haptics.tap, Haptics.lift, Haptics.select]
    for fire in kinds { fire() }
    XCTAssertEqual(kinds.count, 3)
  }
}
