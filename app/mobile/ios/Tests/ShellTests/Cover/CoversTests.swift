import UIKit
import XCTest

@testable import Crowbar

final class CoversTests: XCTestCase {
  @MainActor
  func testACoverAskedForWhileAnotherClosesComesAfterIt() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let (first, second) = (HandController(), HandController())
    let cover = covers.put(first) { XCTFail("Rust closed it itself") }
    root.arrive()
    XCTAssertIdentical(root.shown, first)
    covers.take(cover)
    covers.put(second) {}
    XCTAssertNil(root.shown)
    root.arrive()
    XCTAssertIdentical(root.shown, second)
  }

  @MainActor
  func testACoverIsLeftOnceByTheFingerAndNeverAfterItWasTaken() {
    let cases: [(taken: Bool, told: Int)] = [(false, 1), (true, 0)]
    for item in cases {
      let root = HandController()
      let covers = Covers(over: root, moves: HandController.moves)
      let controller = HandController()
      var told = 0
      let cover = covers.put(controller) { told += 1 }
      root.arrive()
      if item.taken { covers.take(cover) }
      root.lose()
      covers.leave(controller)
      covers.leave(controller)
      XCTAssertEqual(told, item.told)
    }
  }
}
