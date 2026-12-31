import UIKit

extension UIViewController {
  @objc func pressShortcut(_ command: UIKeyCommand) {
    let catchers = view.interactions.compactMap { $0 as? ShortcutCatcher }
    catchers.first?.press(command)
  }
}
