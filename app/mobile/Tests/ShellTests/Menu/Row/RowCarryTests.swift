import UIKit
import XCTest

@testable import Crowbar

final class RowCarryTests: XCTestCase {
  private static let screen = CGRect(x: 0, y: 0, width: 400, height: 800)
  private static let row = """
    {"kind":"row","row":{"id":"one","corner":0,"groups":[],"movable":true,\
    "frame":{"x":10,"y":20,"width":30,"height":40}}}
    """
  private static let middle = CGPoint(x: 25, y: 40)

  private final class Watched: UIPanGestureRecognizer {
    private(set) var switches: [Bool] = []

    override var isEnabled: Bool {
      didSet { switches.append(isEnabled) }
    }
  }

  @MainActor
  func testAViewIsReadyToLiftItsRowsAndToTakeThem() {
    let host = UIView(frame: Self.screen)
    let carry = carry(in: host, rust: Rust())
    let drags = host.interactions.compactMap { $0 as? UIDragInteraction }
    let drops = host.interactions.compactMap { $0 as? UIDropInteraction }
    XCTAssertEqual(drags.map(\.isEnabled), [true])
    XCTAssertIdentical(drags.first?.delegate, carry)
    XCTAssertIdentical(drops.first?.delegate, carry)
  }

  @MainActor
  func testOnlyAMovableRowIsLifted() {
    let cases = [
      (Self.row, 1),
      (Self.row.replacing("true", with: "false"), 0),
      (#"{"kind":"row","row":null}"#, 0),
    ]
    let host = UIView(frame: Self.screen)
    for (answer, lifted) in cases {
      let carry = carry(in: host, rust: Rust(answering: Data(answer.utf8)))
      let drag = UIDragInteraction(delegate: carry)
      let items = carry.dragInteraction(drag, itemsForBeginning: HandDrag())
      XCTAssertEqual(items.count, lifted)
    }
  }

  @MainActor
  func testARowWithoutAPictureIsLiftedAllTheSame() throws {
    let stage = Stage.lit()
    let carry = lifted(in: stage.view, rust: lifting("move"))
    let drag = UIDragInteraction(delegate: carry)
    let item = UIDragItem(itemProvider: NSItemProvider())
    let preview = carry.dragInteraction(drag, previewForLifting: item, session: HandDrag())
    XCTAssertIdentical(try XCTUnwrap(preview).view, stage.view)
  }

  @MainActor
  func testAFingerThatLiftsARowSlidesNothingAnyMore() {
    let (host, rust, pan) = (UIView(frame: Self.screen), Rust(), Watched())
    let carry = carry(in: host, rust: rust, pan: pan)
    let drag = UIDragInteraction(delegate: carry)
    carry.dragInteraction(drag, willAnimateLiftWith: HandAnimator(), session: HandDrag())
    XCTAssertEqual(pan.switches, [false, true])
  }

  @MainActor
  func testARowIsCarriedInItsFullSize() {
    let carry = carry(in: UIView(frame: Self.screen), rust: Rust())
    let drag = UIDragInteraction(delegate: carry)
    XCTAssertTrue(carry.dragInteraction(drag, prefersFullSizePreviewsFor: HandDrag()))
  }

  @MainActor
  func testRustSaysWhatADropWouldDo() {
    let cases: [(String, UIDropOperation)] = [
      ("move", .move), ("forbidden", .forbidden), ("cancel", .cancel),
    ]
    for (told, proposed) in cases {
      let rust = lifting(told)
      let host = UIView(frame: Self.screen)
      let carry = lifted(in: host, rust: rust)
      let drop = UIDropInteraction(delegate: carry)
      let proposal = carry.dropInteraction(drop, sessionDidUpdate: HandDrop(at: Self.middle))
      XCTAssertEqual(proposal.operation, proposed)
      XCTAssertTrue(proposal.prefersFullSizePreview)
      XCTAssertEqual(rust.told.last, question(.moved, at: Self.middle))
    }
  }

  @MainActor
  func testTheDropIsToldWhereTheDropSessionHasTheFinger() {
    let rust = lifting("move")
    let host = UIView(frame: Self.screen)
    let carry = lifted(in: host, rust: rust)
    let finger = CGPoint(x: 100, y: 200)
    carry.dropInteraction(UIDropInteraction(delegate: carry), performDrop: HandDrop(at: finger))
    XCTAssertEqual(rust.told.dropFirst(), [question(.ended, at: finger)])
  }

  @MainActor
  func testARowHasLandedOnlyWhenTheDropAnimationIsOver() {
    let rust = lifting("move")
    let host = UIView(frame: Self.screen)
    let carry = lifted(in: host, rust: rust)
    let drop = UIDropInteraction(delegate: carry)
    let animator = HandAnimator()
    let item = UIDragItem(itemProvider: NSItemProvider())
    carry.dropInteraction(drop, item: item, willAnimateDropWith: animator)
    let drag = UIDragInteraction(delegate: carry)
    carry.dragInteraction(drag, session: HandDrag(), didEndWith: .move)
    XCTAssertEqual(rust.told.dropFirst(), [])
    animator.finish()
    XCTAssertEqual(rust.told.dropFirst(), [.landed])
  }

  @MainActor
  func testADragThatIsCancelledHasItsPlaceBeforeItFliesAndLandsWhenItIsThere() {
    for operation in [UIDropOperation.cancel, .forbidden] {
      let rust = lifting("cancel")
      let host = UIView(frame: Self.screen)
      let carry = lifted(in: host, rust: rust)
      let drag = UIDragInteraction(delegate: carry)
      let animator = HandAnimator()
      let item = UIDragItem(itemProvider: NSItemProvider())
      carry.dragInteraction(drag, session: HandDrag(), willEndWith: operation)
      let calledOff = question(.cancelled, at: Self.middle)
      XCTAssertEqual(rust.told.dropFirst(), [calledOff])
      carry.dragInteraction(drag, item: item, willAnimateCancelWith: animator)
      carry.dragInteraction(drag, session: HandDrag(), didEndWith: operation)
      XCTAssertEqual(rust.told.dropFirst(), [calledOff])
      animator.finish()
      XCTAssertEqual(rust.told.dropFirst(), [calledOff, .landed])
    }
  }

  @MainActor
  func testADropIsNotCalledOffWhenItEnds() {
    let rust = lifting("move")
    let host = UIView(frame: Self.screen)
    let carry = lifted(in: host, rust: rust)
    let drag = UIDragInteraction(delegate: carry)
    carry.dragInteraction(drag, session: HandDrag(), willEndWith: .move)
    XCTAssertEqual(rust.told.dropFirst(), [])
  }

  @MainActor
  private func carry(
    in host: UIView,
    rust: Rust,
    pan: UIPanGestureRecognizer = UIPanGestureRecognizer()
  ) -> RowCarry {
    let answers = Answers(ask: rust.ask)
    return RowCarry(
      in: host,
      pictures: RowPictures { _, _ in nil },
      fingers: Fingers(on: UIViewController(), pan: pan, answers: answers, tell: rust.say),
      wire: Wire(ask: rust.ask, say: rust.say)
    )
  }

  @MainActor
  private func lifted(
    in host: UIView,
    rust: Rust
  ) -> RowCarry {
    let carry = carry(in: host, rust: rust)
    let drag = UIDragInteraction(delegate: carry)
    _ = carry.dragInteraction(drag, itemsForBeginning: HandDrag())
    return carry
  }

  @MainActor
  private func lifting(_ operation: String) -> Rust {
    let drop = #"{"kind":"drop","operation":"\#(operation)","frame":null}"#
    return Rust(each: { message in
      Data((message.name == "findRow" ? Self.row : drop).utf8)
    })
  }

  private func question(
    _ phase: Phase,
    at point: CGPoint
  ) -> Message {
    .carry(row: "one", place: Spot(point), phase: phase)
  }
}
