enum SheetTap {
  static func isFelt(_ message: Message) -> Bool {
    switch message {
    case .set(_, .text), .set(_, .texts): false
    case .moveDot, .setStrength, .setDepth: false
    default: true
    }
  }
}
