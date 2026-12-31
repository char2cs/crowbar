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
  func testRustHearsThatAnAlertClosedUnlessItClosedItItself() throws {
    let request: AlertRequest = try Contract.read("requests", "alert")
    let cases: [(close: @MainActor (Alerts, Covers) -> Void, isShown: Bool, told: [Message])] = [
      ({ alerts, _ in alerts.close("another") }, true, []),
      ({ alerts, _ in alerts.close(request.id) }, false, []),
      ({ _, covers in covers.clear() }, false, [.closed(id: request.id)]),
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
