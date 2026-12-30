import XCTest

@testable import Crowbar

final class TextureTurnTests: XCTestCase {
  private struct Case {
    let translation: CGSize
    let depth: Double
    let isTap: Bool
  }

  func testPullingUpDeepensTheTextureAndASmallMoveIsATap() {
    let start = ThemeAmount(value: 5, least: 0, most: 15, step: 1)
    let turn = TextureTurn(start: start)
    let cases = [
      Case(translation: CGSize(width: 0, height: 0), depth: 5, isTap: true),
      Case(translation: CGSize(width: 3, height: -3), depth: 6, isTap: true),
      Case(translation: CGSize(width: 0, height: -12), depth: 7, isTap: false),
      Case(translation: CGSize(width: 0, height: 12), depth: 3, isTap: false),
      Case(translation: CGSize(width: 0, height: 600), depth: 0, isTap: false),
    ]
    for item in cases {
      XCTAssertEqual(turn.value(after: item.translation), item.depth)
      XCTAssertEqual(TextureTurn.isTap(item.translation), item.isTap)
    }
  }
}
