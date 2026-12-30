import UIKit

@MainActor
final class Shortcuts {
  private weak var host: UIViewController?
  private let catcher: ShortcutCatcher
  private var commands: [UIKeyCommand] = []

  init(
    on host: UIViewController,
    say: @escaping Message.Say
  ) {
    self.host = host
    catcher = ShortcutCatcher(say: say)
    host.view.addInteraction(catcher)
  }

  func follow(_ items: [Shortcut]) {
    guard let host else { return }
    for command in commands { host.removeKeyCommand(command) }
    commands = items.map { $0.command(#selector(UIViewController.pressShortcut)) }
    for command in commands { host.addKeyCommand(command) }
  }
}
