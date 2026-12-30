import XCTest

@testable import Crowbar

final class TicksTests: XCTestCase {
  @MainActor
  func testEachTickIsPlayedByTheSameOwner() {
    let ticks = Ticks()
    for tick in Tick.allCases {
      XCTAssertNoThrow(ticks.play(tick))
    }
  }
}
