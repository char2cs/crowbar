import XCTest

@MainActor
final class SimulatorHand: Hand {
  private let heard: () -> Issues
  private let clock: RestClock
  private let apps: AppHand
  private let touch: TouchHand
  private let looks: LookHand

  init(heard: @escaping () -> Issues) {
    let app = XCUIApplication()
    self.heard = heard
    clock = RestClock(app: app)
    apps = AppHand(app: app)
    looks = LookHand(app: app)
    touch = TouchHand(app: app, looks: looks)
  }

  func follow(_ order: Order) -> Answer {
    autoreleasepool { answer(order) }
  }

  private func answer(_ order: Order) -> Answer {
    var answer = attempt(order)
    answer.id = order.id
    answer.timesAtRest = clock.times()
    let issues = heard()
    let isUntold = answer.problem == nil && !issues.problems.isEmpty
    if isUntold { answer.problem = issues.problems.joined(separator: "\n") }
    if !issues.warnings.isEmpty { answer.warnings = issues.warnings }
    return answer
  }

  private func attempt(_ order: Order) -> Answer {
    do {
      return try settled(order)
    } catch {
      return Answer(problem: (error as? Problem)?.what ?? "\(error)")
    }
  }

  private func settled(_ order: Order) throws -> Answer {
    guard order.settles == .rest else { return try does(order) }
    let before = apps.startsAnew(order.command) ? 0 : clock.times() ?? 0
    let answer = try does(order)
    try clock.wait(after: before, patience: order.patience)
    return answer
  }

  private func does(_ order: Order) throws -> Answer {
    switch order.command {
    case .app(let command): try apps.follow(command, patience: order.patience)
    case .touch(let command): try touch.follow(command, patience: order.patience)
    case .keys(let command): try touch.follow(command)
    case .look(let command): return try looks.follow(command, patience: order.patience)
    }
    return Answer()
  }
}
