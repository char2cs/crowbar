import UIKit
import XCTest

@testable import Crowbar

final class ShortcutsTests: XCTestCase {
  @MainActor
  func testOnlyTheLastShortcutsStay() {
    let host = UIViewController()
    let shortcuts = Shortcuts(on: host) { _ in }
    let cases = [["n", "k"], ["k"], []]
    for keys in cases {
      shortcuts.follow(keys.map { Shortcut(id: $0, key: $0, modifiers: [.command], title: $0) })
      XCTAssertEqual(host.keyCommands?.compactMap(\.input) ?? [], keys)
    }
  }
}
