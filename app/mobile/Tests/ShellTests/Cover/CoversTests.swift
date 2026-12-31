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

  @MainActor
  func testClearingLeavesEveryCoverOnceAndTheNextOneComesAfterThem() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let (below, above, next) = (HandController(), HandController(), HandController())
    var told: [String] = []
    covers.put(below) { told.append("below") }
    root.arrive()
    covers.put(above) { told.append("above") }
    below.arrive()
    covers.clear()
    covers.put(next) { told.append("next") }
    XCTAssertEqual(told, ["below", "above"])
    XCTAssertNil(root.shown)
    root.arrive()
    XCTAssertIdentical(root.shown, next)
  }

  @MainActor
  func testACoverThatIOSRefusesIsLeftAndTheNextOneComes() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    var told = 0
    root.refuses = true
    covers.put(HandController()) { told += 1 }
    root.refuses = false
    let next = HandController()
    covers.put(next) {}
    XCTAssertEqual(told, 1)
    XCTAssertIdentical(root.shown, next)
  }

  @MainActor
  func testACoverThatClosedItselfIsLeftBeforeTheNextOneComes() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    var told = 0
    covers.put(HandController()) { told += 1 }
    root.arrive()
    root.lose()
    let next = HandController()
    let cover = covers.put(next) {}
    root.arrive()
    XCTAssertEqual(told, 1)
    XCTAssertIdentical(root.shown, next)
    covers.take(cover)
    root.arrive()
    XCTAssertNil(root.shown)
  }

  @MainActor
  func testACoverWaitsForWhatIsAlreadyMoving() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let controller = HandController()
    root.turns = true
    covers.put(controller) { XCTFail("Nobody closed it") }
    XCTAssertNil(root.shown)
    root.turns = false
    root.arrive()
    XCTAssertIdentical(root.shown, controller)
  }
}
