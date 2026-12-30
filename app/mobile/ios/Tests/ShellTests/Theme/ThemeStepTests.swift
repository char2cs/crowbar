import XCTest

@testable import Crowbar

final class ThemeStepTests: XCTestCase {
  func testTheStepsAreThoseOfTheContractAndNoTwoLookTheSame() throws {
    let steps = ThemeStep.allCases
    XCTAssertEqual(Set(steps.map(\.rawValue)), try Contract.names("themeSteps"))
    XCTAssertEqual(Set(steps.map(\.title)).count, steps.count)
    XCTAssertEqual(Set(steps.map { "\($0.icon)" }).count, steps.count)
  }
}
