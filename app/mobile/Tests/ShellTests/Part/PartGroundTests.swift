import SwiftUI
import XCTest

@testable import Crowbar

final class PartGroundTests: XCTestCase {
  func testAButtonAsLargeAsItsRowHasNoShadowThatTheRowCuts() {
    let cases: [(DynamicTypeSize, PartGround)] = [
      (.large, .glass), (.xxxLarge, .glass), (.accessibility1, .flat), (.accessibility5, .flat),
    ]
    for (size, ground) in cases {
      XCTAssertEqual(PartGround(at: size), ground, "\(size)")
    }
  }
}
