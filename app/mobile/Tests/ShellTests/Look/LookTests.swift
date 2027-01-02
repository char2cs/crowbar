import SwiftUI
import XCTest

@testable import Crowbar

final class LookTests: XCTestCase {
  private struct Case {
    let role: PartRole
    let isEnabled: Bool
    let color: Color
  }

  @MainActor
  func testTheColoursOfThePhoneHoldUntilRustSendsOnes() throws {
    let look = Look()
    let window = UIWindow()
    let request: LookRequest = try Contract.read("requests", "look")
    XCTAssertEqual(look.danger, .red)
    look.follow(request, on: window)
    let cases = [
      (look.surface, request.colors.surface),
      (look.raised, request.colors.raised),
      (look.text, request.colors.text),
      (look.quiet, request.colors.quiet),
      (look.accent, request.colors.accent),
      (look.onAccent, request.colors.onAccent),
      (look.danger, request.colors.danger),
    ]
    for (color, tint) in cases {
      XCTAssertEqual(color, tint.color)
    }
    XCTAssertEqual(window.overrideUserInterfaceStyle, .dark)
    XCTAssertEqual(look.soft, request.colors.text.color.opacity(0.07))
  }

  @MainActor
  func testTheWordsOfAButtonCanBeReadOnItsGround() throws {
    let look = Look()
    look.follow(try Contract.read("requests", "look"), on: UIWindow())
    let cases = [
      Case(role: .main, isEnabled: true, color: look.onAccent),
      Case(role: .main, isEnabled: false, color: look.quiet),
      Case(role: .dangerous, isEnabled: true, color: look.danger),
      Case(role: .plain, isEnabled: true, color: look.text),
      Case(role: .cancel, isEnabled: true, color: look.text),
    ]
    for item in cases {
      let button = ActionButton(id: "one", title: "One", role: item.role, enabled: item.isEnabled)
      XCTAssertEqual(look.words(on: button), item.color)
    }
  }
}
