import XCTest

@testable import Crowbar

final class TextureHandTests: XCTestCase {
  private struct Case {
    let depth: Double
    let lit: Int
    let degrees: Double
  }

  func testTheTicksAreLitUpToTheHand() {
    let cases = [
      Case(depth: 0, lit: 0, degrees: 0),
      Case(depth: 7.5, lit: 9, degrees: 168.75),
      Case(depth: 15, lit: 16, degrees: 337.5),
    ]
    for item in cases {
      let amount = ThemeAmount(value: item.depth, least: 0, most: 15, step: 1)
      let hand = TextureHand(amount: amount)
      let lit = (0..<TextureHand.ticks).filter(hand.isLit)
      XCTAssertEqual(lit.count, item.lit)
      XCTAssertEqual(hand.degrees, item.degrees)
    }
    XCTAssertEqual(TextureHand.degrees(of: 4), 90)
  }
}
