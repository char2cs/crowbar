import UIKit

struct Shortcut: Decodable, Equatable {
  @MainActor private static let named: [String: String] = [
    "enter": "\r",
    "tab": "\t",
    "space": " ",
    "backspace": UIKeyCommand.inputDelete,
    "escape": UIKeyCommand.inputEscape,
    "up": UIKeyCommand.inputUpArrow,
    "down": UIKeyCommand.inputDownArrow,
    "left": UIKeyCommand.inputLeftArrow,
    "right": UIKeyCommand.inputRightArrow,
  ]

  let id: String
  let key: String
  let modifiers: [Modifier]
  let title: String

  @MainActor
  func command(_ action: Selector) -> UIKeyCommand {
    let command = UIKeyCommand(
      title: title,
      action: action,
      input: Self.named[key, default: key],
      modifierFlags: modifiers.reduce(into: []) { $0.insert($1.flag) },
      propertyList: id
    )
    command.wantsPriorityOverSystemBehavior = true
    return command
  }
}
