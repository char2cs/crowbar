import XCTest

@MainActor
struct TouchHand {
  private static let untilLifted = 0.6

  let app: XCUIApplication
  let looks: LookHand

  func follow(
    _ command: TouchCommand,
    patience: Double
  ) throws {
    let middle = { try middle(of: $0, patience: patience) }
    switch command {
    case .tap(let target): try middle(target).tap()
    case .tapTwice(let target): try middle(target).doubleTap()
    case .hold(let target, let seconds): try middle(target).press(forDuration: seconds)
    case .carry(let target, let end): try carry(middle(target), to: end)
    case .move(let fingers): try TouchEvent(fingers).happen()
    }
  }

  func follow(_ command: KeyCommand) throws {
    switch command {
    case .type(let text): try TouchEvent(typing: text).happen()
    case .erase(let count):
      let back = String(repeating: XCUIKeyboardKey.delete.rawValue, count: count)
      try TouchEvent(typing: back).happen()
    case .press(let key, let held):
      press(try PressedKey(key), holding: XCUIElement.KeyModifierFlags(held.map(\.flag)))
    }
  }

  private func press(
    _ key: PressedKey,
    holding flags: XCUIElement.KeyModifierFlags
  ) {
    switch key {
    case .letter(let letter): app.typeKey(letter, modifierFlags: flags)
    case .named(let named): app.typeKey(named.keyboard, modifierFlags: flags)
    }
  }

  private func middle(
    of target: Target,
    patience: Double
  ) throws -> XCUICoordinate {
    let middle = try looks.standing(target, patience: patience).area.middle
    return place(across: middle.across, down: middle.down)
  }

  private func carry(
    _ start: XCUICoordinate,
    to end: FingerPoint
  ) {
    start.press(
      forDuration: Self.untilLifted,
      thenDragTo: place(across: end.across, down: end.down),
      withVelocity: .slow,
      thenHoldForDuration: end.lies ?? 0
    )
  }

  private func place(
    across: Double,
    down: Double
  ) -> XCUICoordinate {
    app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: across, dy: down))
  }
}
