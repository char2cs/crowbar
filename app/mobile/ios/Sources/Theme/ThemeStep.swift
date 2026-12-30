enum ThemeStep: String, Codable, CaseIterable {
  case addDot, removeDot, nextHarmony, nextSwatches, previousSwatches

  var icon: Symbol {
    switch self {
    case .addDot: .named("Plus")
    case .removeDot: .named("Minus")
    case .nextHarmony: .named("ShareNetwork")
    case .nextSwatches: .named("CaretRight")
    case .previousSwatches: .named("CaretLeft")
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
