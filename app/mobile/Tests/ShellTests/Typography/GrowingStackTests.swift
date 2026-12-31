import SwiftUI
import XCTest

@testable import Crowbar

final class GrowingStackTests: XCTestCase {
  @MainActor
  func testItsPartsStandUnderEachOtherAtTheAccessibilitySizes() {
    let side: CGFloat = 10
    let stack = GrowingStack(spacing: side) {
      Color.clear.frame(width: side, height: side)
      Color.clear.frame(width: side, height: side)
    }
    let cases: [(DynamicTypeSize, CGFloat)] = [
      (.large, side), (.xxxLarge, side), (.accessibility1, side * 3), (.accessibility5, side * 3),
    ]
    for (size, height) in cases {
      XCTAssertEqual(Sized(textSize: size).height(stack), height, "\(size)")
    }
  }
}
