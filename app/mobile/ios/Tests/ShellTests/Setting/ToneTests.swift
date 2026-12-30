import SwiftUI
import XCTest

@testable import Crowbar

final class ToneTests: XCTestCase {
  @MainActor
  func testTheTonesAreThoseOfTheContractAndEachHasItsColour() throws {
    let look = Look()
    let cases: [(Tone, Color)] = [
      (.neutral, look.quiet),
      (.pending, look.quiet),
      (.success, .green),
      (.warning, .orange),
      (.error, look.danger),
    ]
    for (tone, color) in cases {
      XCTAssertEqual(tone.color(look), color)
    }
    XCTAssertEqual(Set(cases.map(\.0.rawValue)), try Contract.names("tones"))
  }
}
