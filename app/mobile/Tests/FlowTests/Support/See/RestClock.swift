import XCTest

@MainActor
struct RestClock {
  private static let name = "crowbar.rest"

  let app: XCUIApplication

  func times() -> Int? {
    guard app.state == .runningForeground else { return nil }
    let rest = app.descendants(matching: .any)[Self.name].firstMatch
    guard rest.exists else { return nil }
    return (rest.value as? String).flatMap(Int.init)
  }

  func wait(
    after before: Int,
    patience: Double
  ) throws {
    let hasRested = Patience(seconds: patience).lasts(until: { (times() ?? 0) > before })
    guard !hasRested else { return }
    let now = times().map(String.init) ?? "no number, \(Self.name) can't be read"
    throw Problem(
      what: "The app did not come to rest again within \(patience) seconds. "
        + "Its count was \(before) before and is \(now)"
    )
  }
}
