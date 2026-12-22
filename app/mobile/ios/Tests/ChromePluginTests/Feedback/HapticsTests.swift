import UIKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class HapticsTests: XCTestCase {
  private struct Fired: Equatable {
    var impacts: [UIImpactFeedbackGenerator.FeedbackStyle] = []
    var selections = 0
  }

  private func fired(_ fire: (Haptics) -> Void) -> Fired {
    var result = Fired()
    fire(Haptics(impact: { result.impacts.append($0) }, selection: { result.selections += 1 }))
    return result
  }

  func testEachFeedbackKindFiresItsGenerator() {
    let cases: [(String, (Haptics) -> Void, Fired)] = [
      ("tap", { $0.tap() }, Fired(impacts: [.light])),
      ("lift", { $0.lift() }, Fired(impacts: [.medium])),
      ("select", { $0.select() }, Fired(selections: 1)),
    ]
    for (name, fire, expected) in cases {
      XCTAssertEqual(fired(fire), expected, name)
    }
  }
}
