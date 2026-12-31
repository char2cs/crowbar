import UIKit
import XCTest

@testable import Crowbar

final class RowCarryTests: XCTestCase {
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
}
