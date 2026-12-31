import UIKit
import XCTest

@testable import Crowbar

final class AlertsTests: XCTestCase {
  @MainActor
  func testAnAlertComesOverWhatIsOpen() throws {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let below = HandController()
    covers.put(below) {}
    root.arrive()
    Alerts(over: covers) { _ in }.show(try Contract.read("requests", "alert"))
    XCTAssertEqual((below.shown as? UIAlertController)?.title, "Rename")
  }

  @MainActor
  func testRustHearsThatAnAlertWasClosedWithoutAnAnswer() throws {
    let (root, rust) = (HandController(), Rust())
    let covers = Covers(over: root, moves: HandController.moves)
    let request: AlertRequest = try Contract.read("requests", "alert")
    Alerts(over: covers, say: rust.say).show(request)
    root.arrive()
    covers.clear()
    XCTAssertEqual(rust.told, [.closed(id: request.id)])
  }
}
