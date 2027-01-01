import UIKit
import XCTest

@testable import Crowbar

final class AlertsTests: XCTestCase {
  private struct Case {
    let close: @MainActor (Alerts, Covers) -> Void
    let isShown: Bool
    let told: [Message]
  }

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
  func testRustHearsThatAnAlertClosedUnlessItClosedItItself() throws {
    let request: AlertRequest = try Contract.read("requests", "alert")
    let cases = [
      Case(close: { alerts, _ in alerts.close("another") }, isShown: true, told: []),
      Case(close: { alerts, _ in alerts.close(request.id) }, isShown: false, told: []),
      Case(
        close: { _, covers in covers.clear() },
        isShown: false,
        told: [.closed(id: request.id)]
      ),
    ]
    for item in cases {
      let (root, rust) = (HandController(), Rust())
      let covers = Covers(over: root, moves: HandController.moves)
      let alerts = Alerts(over: covers, say: rust.say)
      alerts.show(request)
      root.arrive()
      item.close(alerts, covers)
      XCTAssertEqual(root.shown != nil, item.isShown)
      XCTAssertEqual(rust.told, item.told)
    }
  }
}
