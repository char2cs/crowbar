import UIKit
import XCTest

@testable import Crowbar

final class ShortcutTests: XCTestCase {
  private struct Case {
    let key: String
    let modifiers: [Modifier]
    let input: String
    let flags: UIKeyModifierFlags
  }

  @MainActor
  func testAShortcutBecomesTheCommandOfItsKey() {
    let cases = [
      Case(key: "n", modifiers: [.command, .shift], input: "n", flags: [.command, .shift]),
      Case(key: "enter", modifiers: [.command], input: "\r", flags: .command),
      Case(key: "escape", modifiers: [], input: UIKeyCommand.inputEscape, flags: []),
      Case(key: "backspace", modifiers: [.option], input: "\u{8}", flags: .alternate),
      Case(key: "up", modifiers: [.option], input: UIKeyCommand.inputUpArrow, flags: .alternate),
    ]
    for item in cases {
      let shortcut = Shortcut(id: "one", key: item.key, modifiers: item.modifiers, title: "One")
      let command = shortcut.command(#selector(UIViewController.pressShortcut))
      XCTAssertEqual(command.input, item.input)
      XCTAssertEqual(command.modifierFlags, item.flags)
      XCTAssertEqual(command.propertyList as? String, "one")
      XCTAssertEqual(command.title, "One")
    }
  }
}
