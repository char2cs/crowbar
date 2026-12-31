import UIKit
import XCTest

@testable import Crowbar

final class RowCarryTests: XCTestCase {
  private struct Case {
    let answer: Data
    let types: [Int]
  }

  @MainActor
  func testAViewIsReadyToLiftItsRowsAndToTakeThem() {
    let host = UIView()
    let carry = RowCarry(in: host, answers: Answers(ask: { _ in Data() }), say: { _ in })
    let drags = host.interactions.compactMap { $0 as? UIDragInteraction }
    let drops = host.interactions.compactMap { $0 as? UIDropInteraction }
    XCTAssertEqual(drags.map(\.isEnabled), [true])
    XCTAssertIdentical(drags.first?.delegate, carry)
    XCTAssertIdentical(drops.first?.delegate, carry)
  }

  @MainActor
  func testOnlyAMovableRowIsLiftedAndItsItemHasAType() throws {
    let fixed = """
      {"kind":"row","row":{"id":"one","corner":0,"groups":[],"movable":false,\
      "frame":{"x":0,"y":0,"width":1,"height":1}}}
      """
    let cases = [
      Case(answer: Data(fixed.replacing("false", with: "true").utf8), types: [1]),
      Case(answer: Data(fixed.utf8), types: []),
      Case(answer: Data(#"{"kind":"row","row":null}"#.utf8), types: []),
    ]
    for item in cases {
      let host = UIView()
      let rust = Rust(answering: item.answer)
      let carry = RowCarry(in: host, answers: Answers(ask: rust.ask), say: rust.say)
      let drag = UIDragInteraction(delegate: carry)
      let items = carry.dragInteraction(drag, itemsForBeginning: HandDrag())
      XCTAssertEqual(items.map(\.itemProvider.registeredTypeIdentifiers.count), item.types)
    }
  }
}
