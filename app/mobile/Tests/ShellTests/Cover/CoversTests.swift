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
    root.arrive()
  }

  @MainActor
  func testACoverThatIOSBringsLaterStaysWithItsOwner() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let (late, next) = (HandController(), HandController())
    root.queues = true
    covers.put(late) { XCTFail("iOS still brings it") }
    covers.put(next) {}
    XCTAssertNil(root.shown)
    root.arrive()
    XCTAssertIdentical(root.shown, late)
    XCTAssertIdentical(late.shown, next)
  }

  @MainActor
  func testACoverThatIOSDropsLaterIsLeftAndTheNextOneComes() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let next = HandController()
    var told = 0
    root.queues = true
    covers.put(HandController()) { told += 1 }
    covers.put(next) {}
    XCTAssertEqual(told, 0)
    root.queues = false
    root.drop()
    XCTAssertEqual(told, 1)
    XCTAssertIdentical(root.shown, next)
  }

  @MainActor
  func testACoverThatStandsIsKeptAlthoughNobodyTellsThatItArrived() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let (first, next) = (HandController(), HandController())
    covers.put(first) { XCTFail("It stands") }
    root.drop()
    covers.put(next) {}
    XCTAssertIdentical(root.shown, first)
    XCTAssertIdentical(first.shown, next)
  }

  @MainActor
  func testTheNextCoverWaitsUntilTheOneThatLeavesByItselfIsGone() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let (alert, next) = (HandController(), HandController())
    let leaves: [@MainActor () -> Void] = [{ covers.leave(alert) }, {}]
    for leave in leaves {
      covers.put(alert) {}
      root.arrive()
      alert.turns = true
      root.lose()
      leave()
      let cover = covers.put(next) { XCTFail("Nobody closed it") }
      XCTAssertNil(root.shown)
      alert.turns = false
      alert.arrive()
      XCTAssertIdentical(root.shown, next)
      root.arrive()
      covers.take(cover)
      root.arrive()
    }
  }

  @MainActor
  func testClearingWhileIOSStillBringsACoverClosesItOnceItIsThere() {
    let root = HandController()
    let covers = Covers(over: root, moves: HandController.moves)
    let next = HandController()
    var told = 0
    root.queues = true
    covers.put(HandController()) { told += 1 }
    covers.clear()
    covers.put(next) {}
    root.queues = false
    root.arrive()
    XCTAssertNil(root.shown)
    root.arrive()
    XCTAssertEqual(told, 1)
    XCTAssertIdentical(root.shown, next)
  }

  @MainActor
  func testADismissalThatIOSMakesLaterIsWaitedFor() {
    var end: CoverMoves.Done = {}
    let hand = HandController.moves
    let moves = CoverMoves(
      present: hand.present,
      dismiss: { end = $1 },
      wait: hand.wait,
      next: hand.next
    )
    let root = HandController()
    let covers = Covers(over: root, moves: moves)
    let (first, next) = (HandController(), HandController())
    let cover = covers.put(first) {}
    root.arrive()
    covers.take(cover)
    covers.put(next) {}
    XCTAssertNil(first.shown)
    root.lose()
    end()
    XCTAssertIdentical(root.shown, next)
  }
}
