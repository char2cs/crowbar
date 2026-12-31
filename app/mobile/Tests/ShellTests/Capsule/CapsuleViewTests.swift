import UIKit
import XCTest

@testable import Crowbar

final class CapsuleViewTests: XCTestCase {
  @MainActor
  func testItStandsInTheMiddleOfItsRoomAndTakesNoTouches() throws {
    let stage = Stage.lit()
    let capsule = CapsuleView(over: stage.view, strip: nil)
    let request: CapsuleRequest = try Contract.read("requests", "capsule")
    capsule.show(request)
    XCTAssertEqual(capsule.frame, request.clip.rect)
    let room = request.frame.rect
    XCTAssertEqual(capsule.card.frame.midX, room.midX, accuracy: 0.5)
    XCTAssertEqual(capsule.card.frame.minY, room.minY)
    XCTAssertEqual(capsule.card.frame.height, room.height)
    XCTAssertLessThan(capsule.card.frame.width, room.width)
    XCTAssertEqual(capsule.card.accessibilityLabel, request.label)
    XCTAssertNil(capsule.hitTest(CGPoint(x: room.midX, y: room.midY), with: nil))
  }

  @MainActor
  func testTheSpinnerRestsOnceTheCapsuleIsGone() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let capsule = CapsuleView(over: stage.view, strip: DotStrip(in: .main))
    capsule.show(try Contract.read("requests", "capsule"))
    capsule.hide()
    let gone = NSPredicate { _, _ in capsule.card.isHidden }
    wait(for: [XCTNSPredicateExpectation(predicate: gone, object: nil)], timeout: 5)
    XCTAssertFalse(capsule.words.mark.spinner.isTurning)
  }

  @MainActor
  func testAComputerThatIsBackTurnsTheSpinnerIntoAMossyDotInPlace() throws {
    let capsule = CapsuleView(over: Stage.lit().view, strip: DotStrip(in: .main))
    let lost: CapsuleRequest = try Contract.read("requests", "capsule")
    let back = CapsuleRequest(
      link: .connected,
      frame: lost.frame,
      clip: lost.clip,
      word: "Connected",
      name: lost.name,
      label: "Connected to \(lost.name)"
    )
    let mark = capsule.words.mark
    let cases = [(lost, 0.0), (back, 1), (lost, 0)]
    for (request, dot) in cases {
      capsule.show(request)
      XCTAssertEqual(mark.dot.alpha, dot)
      XCTAssertEqual(capsule.words.word.text, request.word)
      XCTAssertEqual(capsule.card.accessibilityLabel, request.label)
      XCTAssertTrue(capsule.card.isStanding)
    }
    XCTAssertNotNil(mark.dot.backgroundColor)
  }
}
