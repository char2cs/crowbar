import SwiftUI
import XCTest

@testable import Crowbar

final class LookTests: XCTestCase {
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
      (look.danger, request.colors.danger),
    ]
    for (color, tint) in cases {
      XCTAssertEqual(color, tint.color)
    }
    XCTAssertEqual(window.overrideUserInterfaceStyle, .dark)
  }
}
