import CoreGraphics
import XCTest

@testable import Crowbar

final class RunningPlanTests: XCTestCase {
  private struct Case {
    let progress: CGFloat
    let items: [RunningPlan.Item]
    let tops: [CGFloat]
  }

  func testClosedItHoldsTheRowsRustPicksAndRaisedEverySpace() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let plan = RunningPlan(content: content, row: 52, heading: 34)
    XCTAssertEqual(plan.closedHeight, 156)
    let cases = [
      Case(
        progress: 0,
        items: [.row("row home drafts"), .row("row home tide"), .more],
        tops: [0, 52, 104]
      ),
      Case(
        progress: 1,
        items: [
          .heading("home"), .row("row home drafts"), .row("row home tide"), .heading("quiver"),
          .row("row quiver map"),
        ],
        tops: [0, 34, 86, 146, 180]
      ),
    ]
    for item in cases {
      let seen = plan.lines(at: item.progress).filter { $0.opacity > 0 }
      XCTAssertEqual(seen.map(\.item), item.items, "\(item.progress)")
      XCTAssertEqual(seen.map(\.top), item.tops, "\(item.progress)")
    }
  }

  func testOnTheWayNoRowIsSmallerOrOverAnotherThatIsSeen() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let plan = RunningPlan(content: content, row: 52, heading: 34)
    let cases: [CGFloat] = [0, 0.1, 0.4, 0.5, 0.6, 0.9, 1]
    for progress in cases { requireApart(plan.lines(at: progress), "\(progress)") }
  }

  private func requireApart(
    _ lines: [RunningPlan.Line],
    _ when: String
  ) {
    XCTAssertTrue(lines.allSatisfy { $0.height >= 34 }, when)
    let seen = lines.filter { $0.opacity > 0 }.sorted { $0.top < $1.top }
    for (above, below) in zip(seen, seen.dropFirst()) {
      XCTAssertGreaterThanOrEqual(below.top, above.top + above.height - 0.001, when)
    }
  }

  func testTheQuietRowOfOtherSpacesStandsAloneWhenNothingRunsHere() {
    let content = RunningContent(
      computer: "studio",
      space: "home",
      heading: nil,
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
    XCTAssertEqual(plan.lines(at: 1).map(\.opacity), [0])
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
