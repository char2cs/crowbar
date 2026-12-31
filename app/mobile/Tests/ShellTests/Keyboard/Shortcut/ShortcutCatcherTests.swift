import UIKit
import XCTest

@testable import Crowbar

final class ShortcutCatcherTests: XCTestCase {
  @MainActor
  func testACommandTellsTheIdOfItsShortcut() {
    let action = #selector(UIViewController.pressShortcut)
    let cases: [(Any?, [Message])] = [("one", [.shortcut(id: "one")]), (nil, [])]
    for (property, told) in cases {
      let rust = Rust()
      let command = UIKeyCommand(action: action, input: "n", propertyList: property)
      ShortcutCatcher(say: rust.say).press(command)
      XCTAssertEqual(rust.told, told)
    }
  }
}
