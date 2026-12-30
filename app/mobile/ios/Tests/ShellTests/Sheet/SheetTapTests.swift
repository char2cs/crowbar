import CoreGraphics
import XCTest

@testable import Crowbar

final class SheetTapTests: XCTestCase {
  func testATapIsFeltAndADragOrTypingIsNot() {
    let cases: [(Message, Bool)] = [
      (.pickModel(provider: "first", model: "small"), true),
      (.set(id: "tools", value: .toggle(true)), true),
      (.set(id: "size", value: .number(1)), true),
      (.set(id: "branch", value: .text("main")), false),
      (.set(id: "folders", value: .texts([])), false),
      (.moveDot(dot: 0, place: Spot(.zero), phase: .moved), false),
      (.setStrength(strength: 1, phase: .moved), false),
      (.setDepth(depth: 1, phase: .moved), false),
    ]
    for (message, isFelt) in cases {
      XCTAssertEqual(SheetTap.isFelt(message), isFelt, "\(message)")
    }
  }
}
