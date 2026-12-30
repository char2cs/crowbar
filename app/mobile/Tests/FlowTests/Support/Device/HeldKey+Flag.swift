import XCTest

extension HeldKey {
  var flag: XCUIElement.KeyModifierFlags {
    switch self {
    case .command: .command
    case .shift: .shift
    case .option: .option
    case .control: .control
    }
  }
}
