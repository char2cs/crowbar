import XCTest

@MainActor
struct AppHand {
  private static let system = "com.apple.springboard"

  let app: XCUIApplication

  func startsAnew(_ command: Command) -> Bool {
    guard case .app(let command) = command else { return false }
    if case .launch = command { return true }
    return command == .comeBack && app.state == .notRunning
  }

  func follow(
    _ command: AppCommand,
    patience: Double
  ) throws {
    switch command {
    case .launch(let arguments):
      app.launchArguments = arguments
      app.launch()
    case .terminate: app.terminate()
    case .leave: XCUIDevice.shared.press(.home)
    case .comeBack: app.activate()
    case .turn(let way): XCUIDevice.shared.orientation = way.device
    case .answerAlert(let button): try answer(button, patience: patience)
    }
  }

  private func answer(
    _ button: String,
    patience: Double
  ) throws {
    let system = XCUIApplication(bundleIdentifier: Self.system)
    let choice = system.alerts.buttons[button].firstMatch
    guard choice.waitForExistence(timeout: patience) else {
      let shown = system.alerts.buttons.allElementsBoundByIndex.map(\.label)
      throw Problem(what: "iOS asks nothing that “\(button)” answers. It offers \(shown)")
    }
    choice.tap()
  }
}
