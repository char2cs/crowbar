import UIKit
import XCTest

@testable import Crowbar

final class SymbolShelfTests: XCTestCase {
  private struct Case {
    let symbol: Symbol
    let side: CGFloat
    let size: CGSize?
  }

  @MainActor
  func testAnImageHasTheSizeThatWasAskedFor() {
    let shelf = SymbolShelf(.main)
    let cases = [
      Case(symbol: .named("Plus"), side: 20, size: CGSize(width: 20, height: 20)),
      Case(symbol: .named("Plus"), side: 44, size: CGSize(width: 44, height: 44)),
      Case(symbol: .named("Unheard"), side: 20, size: nil),
    ]
    for item in cases {
      XCTAssertEqual(shelf.image(item.symbol, side: item.side)?.size, item.size)
    }
  }
}
