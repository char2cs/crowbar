import XCTest

extension NamedKey {
  var keyboard: XCUIKeyboardKey {
    switch self {
    case .delete: .delete
    case .escape: .escape
    case .return: .return
    case .tab: .tab
    case .upArrow: .upArrow
    case .downArrow: .downArrow
    case .leftArrow: .leftArrow
    case .rightArrow: .rightArrow
    }
  }
}
