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
  func testAnAlertThatRustClosesGoesAndSaysNothing() throws {
    let (root, rust) = (HandController(), Rust())
    let alerts = Alerts(over: Covers(over: root, moves: HandController.moves), say: rust.say)
    let request: AlertRequest = try Contract.read("requests", "alert")
    alerts.show(request)
    root.arrive()
    alerts.close("another")
    XCTAssertNotNil(root.shown)
    alerts.close(request.id)
    XCTAssertNil(root.shown)
    XCTAssertEqual(rust.told, [])
  }
}
