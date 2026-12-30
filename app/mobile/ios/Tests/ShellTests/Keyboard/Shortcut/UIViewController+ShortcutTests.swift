import UIKit
import XCTest

@testable import Crowbar

final class UIViewControllerShortcutTests: XCTestCase {
  @MainActor
  func testAControllerHandsTheCommandToTheCatcherOnItsView() {
    let controller = UIViewController()
    let rust = Rust()
    let shortcut = Shortcut(id: "one", key: "n", modifiers: [.command], title: "One")
    let command = shortcut.command(#selector(UIViewController.pressShortcut))
    controller.pressShortcut(command)
    controller.catchShortcuts(for: rust)
    controller.pressShortcut(command)
    XCTAssertEqual(rust.told, [.shortcut(id: "one")])
  }
}

extension UIViewController {
  fileprivate func catchShortcuts(for rust: Rust) {
    view.addInteraction(ShortcutCatcher(say: rust.say))
  }
}
