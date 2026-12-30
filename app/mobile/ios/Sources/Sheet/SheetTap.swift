enum SheetTap {
  static func felt(
    _ play: @escaping @MainActor (Tick) -> Void,
    then say: @escaping Message.Say
  ) -> Message.Say {
    { message in
      if isFelt(message) { play(.selection) }
      say(message)
    }
  }

  private static func isFelt(_ message: Message) -> Bool {
    switch message {
    case .set(_, .text), .set(_, .texts): false
    case .moveDot, .setStrength, .setDepth: false
    default: true
    }
  }
}
