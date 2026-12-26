import UIKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class HapticsTests: XCTestCase {
  private struct Fired: Equatable {
    var impacts: [UIImpactFeedbackGenerator.FeedbackStyle] = []
    var selections = 0
  }

  private struct FeedbackCase {
    let name: String
    let fire: (Haptics) -> Void
    let expected: Fired
  }

  private func fired(_ fire: (Haptics) -> Void) -> Fired {
    var result = Fired()
    fire(Haptics(impact: { result.impacts.append($0) }, selection: { result.selections += 1 }))
    return result
  }

  func testEachFeedbackKindFiresItsGenerator() {
    let cases = [
      FeedbackCase(name: "tap", fire: { $0.tap() }, expected: Fired(impacts: [.light])),
      FeedbackCase(name: "lift", fire: { $0.lift() }, expected: Fired(impacts: [.medium])),
      FeedbackCase(name: "select", fire: { $0.select() }, expected: Fired(selections: 1)),
    ]
    for item in cases {
      XCTAssertEqual(fired(item.fire), item.expected, item.name)
    }
  }
}
