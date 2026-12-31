import XCTest

@MainActor
struct TouchHand {
  let app: XCUIApplication
  let looks: LookHand

  func follow(_ command: TouchCommand) throws {
    switch command {
    case .tap(let target): try middle(of: target).tap()
    case .tapTwice(let target): try middle(of: target).doubleTap()
    case .hold(let target, let seconds): try middle(of: target).press(forDuration: seconds)
    case .move(let fingers): try TouchEvent(fingers).happen()
    }
  }

  func follow(_ command: KeyCommand) throws {
    switch command {
    case .type(let text): try TouchEvent(typing: text).happen()
    case .press(let key, let held):
      app.typeKey(key, modifierFlags: XCUIElement.KeyModifierFlags(held.map(\.flag)))
    }
  }

  private func middle(of target: Target) throws -> XCUICoordinate {
    let middle = try looks.screen().part(target).area.middle
    let offset = CGVector(dx: middle.across, dy: middle.down)
    return app.coordinate(withNormalizedOffset: .zero).withOffset(offset)
  }
}
