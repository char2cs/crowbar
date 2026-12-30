import XCTest

@testable import Crowbar

final class TickTests: XCTestCase {
  func testTheTicksAreThoseOfTheContract() throws {
    XCTAssertEqual(Set(Tick.allCases.map(\.rawValue)), try Contract.names("ticks"))
  }
}
