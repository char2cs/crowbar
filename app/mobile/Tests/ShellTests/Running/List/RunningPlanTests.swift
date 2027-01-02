import CoreGraphics
import XCTest

@testable import Crowbar

final class RunningPlanTests: XCTestCase {
  func testClosedItHoldsTheRowsRustPicksAndRaisedEverySpace() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let plan = RunningPlan(content: content, row: 52, heading: 34)
    XCTAssertEqual(plan.closedHeight, 156)
    let cases: [(CGFloat, [RunningPlan.Item], [CGFloat])] = [
      (0, [.row("row home drafts"), .row("row home tide"), .more], [0, 52, 104]),
      (
        1,
        [
          .heading("home"), .row("row home drafts"), .row("row home tide"), .heading("quiver"),
          .row("row quiver map"),
        ],
        [0, 34, 86, 146, 180]
      ),
    ]
    for (progress, items, tops) in cases {
      let seen = plan.lines(at: progress).filter { $0.height > 0 }
      XCTAssertEqual(seen.map(\.item), items, "\(progress)")
      XCTAssertEqual(seen.map(\.top), tops, "\(progress)")
    }
  }

  func testTheQuietRowOfOtherSpacesStandsAloneWhenNothingRunsHere() {
    let content = RunningContent(
      computer: "studio",
      space: "home",
      rows: [],
      more: "3 in Quiver and Asynx",
      spaces: [],
      empty: nil,
      search: "",
      newThread: "New thread",
      text: .usual
    )
    let plan = RunningPlan(content: content, row: 52, heading: 34)
    XCTAssertEqual(plan.closedHeight, 52)
    XCTAssertEqual(plan.lines(at: 0).map(\.item), [.more])
    XCTAssertEqual(plan.lines(at: 1).map(\.height), [0])
  }

  func testARowThatNeedsMoreRoomHasIt() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let plan = RunningPlan(content: content, row: 52, heading: 34, tall: ["row home drafts": 120])
    XCTAssertEqual(plan.closedHeight, 224)
    XCTAssertEqual(plan.lines(at: 0).first { $0.item == .row("row home tide") }?.top, 120)
  }

  func testWithNothingToShowItIsEmpty() {
    let plan = RunningPlan(content: nil, row: 52, heading: 34)
    XCTAssertEqual(plan.closedHeight, 0)
    XCTAssertEqual(plan.lines(at: 1), [])
  }
}
