import OSLog
import XCTest

final class HandTests: XCTestCase {
  private static let port = "CROWBAR_FLOW_PORT"

  private let issues = OSAllocatedUnfairLock(initialState: Issues())

  override func record(_ issue: XCTIssue) {
    let text = issue.compactDescription
    let isWarning = issue.severity == .warning
    issues.withLock { heard in
      if isWarning { return heard.warnings.append(text) }
      heard.problems.append(text)
    }
    super.record(issue)
  }

  private func heard() -> Issues {
    issues.withLock { heard in
      defer { heard = Issues() }
      return heard
    }
  }

  @MainActor
  func testDoesWhatTheRunnerSays() throws {
    continueAfterFailure = true
    let named = ProcessInfo.processInfo.environment[Self.port]
    let port = try XCTUnwrap(named.flatMap(Int.init), "Start this with make e2e-phone")
    try Stillness.stopWaitingForIt()
    let runner = try RunnerWire(port: port)
    let hand = SimulatorHand(heard: heard)
    try Flow(next: runner.next, send: runner.send, hand: hand).run()
  }
}
