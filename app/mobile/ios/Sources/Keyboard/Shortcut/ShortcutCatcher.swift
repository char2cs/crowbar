import UIKit

@MainActor
final class ShortcutCatcher: NSObject, UIInteraction {
  private(set) weak var view: UIView?
  private let say: Message.Say

  init(say: @escaping Message.Say) {
    self.say = say
  }

  func willMove(to view: UIView?) {}

  func didMove(to view: UIView?) {
    self.view = view
  }

  func press(_ command: UIKeyCommand) {
    guard let id = command.propertyList as? String else { return }
    say(.shortcut(id: id))
  }
}
