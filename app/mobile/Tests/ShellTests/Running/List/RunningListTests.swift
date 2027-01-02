import UIKit
import XCTest

@testable import Crowbar

final class RunningListTests: XCTestCase {
  @MainActor
  func testWithReducedMotionARowThatIsDoneFadesAndNoneSlides() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let list = RunningList(symbols: SymbolShelf(.main), say: { _ in })
    list.motion = { .fade }
    list.frame = CGRect(x: 0, y: 0, width: 380, height: 156)
    stage.view.addSubview(list)
    let content: RunningContent = try Contract.read("requests", "running")
    list.show(content)
    let done = try XCTUnwrap(list.rows[.row("row home drafts")])
    let stays = try XCTUnwrap(list.rows[.row("row home tide")])
    list.show(content.without("row home drafts"))
    XCTAssertNil(done.superview)
    XCTAssertEqual(stays.frame.minY, 0)
    XCTAssertFalse(stays.layer.animationKeys()?.contains("position") ?? false)
  }

  @MainActor
  func testThatNothingRunsIsSaidFromTheLeftInTheColorOfTheText() throws {
    let look: LookRequest = try Contract.read("requests", "look")
    let list = RunningList(symbols: SymbolShelf(.main), say: { _ in })
    list.show(.idle)
    XCTAssertEqual(list.nothing.textAlignment, .natural)
    list.follow(look.colors)
    XCTAssertEqual(list.nothing.textColor, look.colors.text.ink)
    let cases: [(CGFloat, CGFloat)] = [(380, 332), (30, 0)]
    for (across, room) in cases {
      list.frame = CGRect(x: 0, y: 0, width: across, height: 156)
      list.lay(at: 1)
      XCTAssertEqual(list.nothing.frame.minX, 24, "\(across)")
      XCTAssertEqual(list.nothing.frame.width, room, "\(across)")
    }
  }

  @MainActor
  func testATapOpensTheThreadAndOneOnTheRestPullsTheCardUp() throws {
    let rust = Rust()
    let list = RunningList(symbols: SymbolShelf(.main), say: rust.say)
    var pulls = 0
    list.pull = { pulls += 1 }
    list.frame = CGRect(x: 0, y: 0, width: 380, height: 156)
    list.show(try Contract.read("requests", "running"))
    let row = try XCTUnwrap(list.rows[.row("row home tide")] as? RunningRowView)
    XCTAssertEqual(row.frame, CGRect(x: 0, y: 52, width: 380, height: 52))
    XCTAssertFalse(list.isScrollEnabled)
    XCTAssertFalse(list.scrollsToTop, "the tap on the status bar is for the page in front")
    row.sendActions(for: .touchUpInside)
    XCTAssertEqual(rust.told, [.openRunning(row: "row home tide")])
    let more = try XCTUnwrap(list.rows[.more] as? RunningRowView)
    more.sendActions(for: .touchUpInside)
    XCTAssertEqual(pulls, 1)
    XCTAssertEqual(list.row(at: CGPoint(x: 100, y: 78))?.id, "row home tide")
    XCTAssertNil(list.row(at: CGPoint(x: 100, y: 130)))
    list.lay(at: 1)
    list.layoutIfNeeded()
    XCTAssertTrue(list.isScrollEnabled)
    XCTAssertEqual(list.contentSize.height, 232)
    XCTAssertEqual(list.edge.frame, list.bounds)
    XCTAssertEqual(list.edge.locations?[1].doubleValue ?? 0, 1 - 14 / 156, accuracy: 0.001)
  }
}
