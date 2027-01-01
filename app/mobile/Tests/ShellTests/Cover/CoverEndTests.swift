import XCTest

@testable import Crowbar

final class CoverEndTests: XCTestCase {
  private struct Case {
    let act: @MainActor (CoverEnd) -> Void
    let told: [CoverEnd.Way]
  }

  @MainActor
  func testAnEndIsToldOnceAndOneThatNobodyReachesAnyMoreIsDropped() {
    let cases = [
      Case(act: { $0.reach() }, told: [.reached]),
      Case(
        act: {
          $0.reach()
          $0.reach()
        },
        told: [.reached]
      ),
      Case(act: { _ in }, told: [.dropped]),
      Case(act: { $0.forget() }, told: []),
    ]
    for item in cases {
      var told: [CoverEnd.Way] = []
      var end: CoverEnd? = CoverEnd { told.append($0) }
      end.map(item.act)
      end = nil
      XCTAssertEqual(told, item.told)
    }
  }
}
