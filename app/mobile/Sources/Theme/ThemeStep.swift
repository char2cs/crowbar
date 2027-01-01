enum ThemeStep: String, Codable, CaseIterable {
  case addDot, removeDot, nextHarmony, nextSwatches, previousSwatches

  var icon: Symbol {
    switch self {
    case .addDot: .own(.plus)
    case .removeDot: .own(.minus)
    case .nextHarmony: .own(.network)
    case .nextSwatches: .own(.caretRight)
    case .previousSwatches: .own(.caretLeft)
    }
  }

  var title: String {
    switch self {
    case .addDot: "Add colour"
    case .removeDot: "Remove colour"
    case .nextHarmony: "Change harmony"
    case .nextSwatches: "More colours"
    case .previousSwatches: "Previous colours"
    }
  }
}
