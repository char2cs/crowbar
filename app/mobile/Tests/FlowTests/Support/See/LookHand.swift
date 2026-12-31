import XCTest

@MainActor
struct LookHand {
  private static let system = "com.apple.springboard"

  let app: XCUIApplication

  func follow(
    _ command: LookCommand,
    patience: Double
  ) throws -> Answer {
    switch command {
    case .list: return Answer(screen: try screen())
    case .alerts: return Answer(screen: try alerts())
    case .picture: return Answer(picture: XCUIScreen.main.screenshot().pngRepresentation)
    case .read(let target):
      let screen = try screen()
      return Answer(screen: Screen(area: screen.area, parts: [try screen.part(target)]))
    case .expect(let target, let wish):
      return try expect(wish, of: target, patience: patience)
    }
  }

  func screen() throws -> Screen {
    try Screen(app.snapshot())
  }

  private func alerts() throws -> Screen {
    let system = XCUIApplication(bundleIdentifier: Self.system)
    let area = Area(system.frame)
    let shown = system.alerts.firstMatch
    guard shown.exists else { return Screen(area: area, parts: []) }
    return try Screen(area: area, parts: Screen(shown.snapshot()).parts)
  }

  private func expect(
    _ wish: Wish,
    of target: Target,
    patience: Double
  ) throws -> Answer {
    let isFulfilled = Patience(seconds: patience)
      .lasts(until: {
        (try? screen())?.fulfils(wish, of: target) ?? false
      })
    guard isFulfilled else {
      let want = wish == .there ? "did not appear" : "did not go away"
      throw Problem(what: "\(target.name) \(want) within \(patience) seconds")
    }
    return Answer()
  }
}
