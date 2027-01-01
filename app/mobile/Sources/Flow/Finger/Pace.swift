struct Pace {
  private static let leastShare = 0.8

  let lasts: Double

  init(lasts: Double) {
    self.lasts = lasts
  }

  init(of fingers: [Finger]) throws {
    lasts = try fingers.compactMap { try $0.steps().last?.time }.max() ?? 0
  }

  func check(took seconds: Double) throws {
    guard seconds < lasts * Self.leastShare else { return }
    throw Problem(what: "iOS played \(lasts) seconds of a finger in \(seconds)")
  }
}
