import UIKit
import XCTest

@testable import Crowbar

final class CapsuleViewTests: XCTestCase {
  @MainActor
  func testItStandsInTheMiddleOfItsRoomAndTakesTheTouchesOnItsGlass() throws {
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
    XCTAssertTrue(capsule.card.isAccessibilityElement)
    XCTAssertTrue(capsule.card.contentView.accessibilityElementsHidden)
    let stands = [(CGFloat.zero, true), (capsule.card.frame.width, false)]
    for (beside, isTaken) in stands {
      let point = capsule.convert(CGPoint(x: room.midX + beside, y: room.midY), from: stage.view)
      XCTAssertEqual(capsule.hitTest(point, with: nil) != nil, isTaken)
    }
    let middle = capsule.convert(CGPoint(x: room.midX, y: room.midY), from: stage.view)
    capsule.hide()
    XCTAssertNil(capsule.hitTest(middle, with: nil))
  }

  @MainActor
  func testItGrowsWithTheTextSizeWhileItStands() throws {
    let stage = Stage.lit()
    stage.size(.small)
    let capsule = CapsuleView(over: stage.view, strip: nil)
    let request: CapsuleRequest = try Contract.read("requests", "capsule")
    capsule.show(request)
    stage.size(.small)
    let before = capsule.card.frame.width
    stage.size(.extraExtraExtraLarge)
    XCTAssertGreaterThan(capsule.card.frame.width, before)
    XCTAssertEqual(capsule.card.frame.midX, request.frame.rect.midX, accuracy: 0.5)
    let name = capsule.words.name
    XCTAssertGreaterThanOrEqual(name.frame.width, name.intrinsicContentSize.width)
    let height = capsule.card.frame.height
    stage.size(.accessibilityExtraExtraExtraLarge)
    XCTAssertGreaterThan(capsule.card.frame.height, height)
    XCTAssertEqual(capsule.card.frame.minY, request.frame.rect.minY, accuracy: 0.5)
    XCTAssertLessThanOrEqual(capsule.card.frame.width, request.frame.rect.width)
  }

  @MainActor
  func testItIsAsHighAsItsRoomUntilTheTextIsLargerThanUsual() throws {
    let stage = Stage.lit()
    let capsule = CapsuleView(over: stage.view, strip: nil)
    let request: CapsuleRequest = try Contract.read("requests", "capsule")
    capsule.show(request)
    let usual: [UIContentSizeCategory] = [.extraSmall, .small, .medium, .large]
    for size in usual {
      stage.size(size)
      XCTAssertEqual(capsule.card.frame.height, request.frame.rect.height, "\(size)")
    }
    let larger: [UIContentSizeCategory] = [
      .extraLarge, .extraExtraLarge, .extraExtraExtraLarge, .accessibilityExtraLarge,
    ]
    var before = request.frame.rect.height
    for size in larger {
      stage.size(size)
      XCTAssertGreaterThan(capsule.card.frame.height, before, "\(size)")
      before = capsule.card.frame.height
    }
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
