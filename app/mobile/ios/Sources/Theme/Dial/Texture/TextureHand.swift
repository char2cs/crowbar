struct TextureHand {
  static let ticks = 16
  static let turn = 360.0

  let amount: ThemeAmount

  var degrees: Double { amount.share * amount.steps / (amount.steps + 1) * Self.turn }

  func isLit(_ tick: Int) -> Bool {
    amount.share > 0 && Double(tick) / Double(Self.ticks) <= amount.share
  }

  static func degrees(of tick: Int) -> Double { turn * Double(tick) / Double(ticks) }
}
