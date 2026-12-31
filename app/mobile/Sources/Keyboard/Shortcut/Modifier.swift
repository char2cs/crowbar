import UIKit

enum Modifier: String, Decodable, CaseIterable {
  case command, shift, option, control

  var flag: UIKeyModifierFlags {
    switch self {
    case .command: .command
    case .shift: .shift
    case .option: .alternate
    case .control: .control
    }
  }
}
