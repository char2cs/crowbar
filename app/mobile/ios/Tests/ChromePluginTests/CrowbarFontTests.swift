import UIKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class CrowbarFontTests: XCTestCase {
  private let sizes: [CGFloat] = [12, 17, 34]
  private let weights: [UIFont.Weight] = [.regular, .medium, .semibold, .bold]

  private func assertSize(
    _ size: CGFloat,
    in fonts: [UIFont]
  ) {
    XCTAssertEqual(fonts.map(\.pointSize), fonts.map { _ in size })
  }

  func testUIFontKeepsTheRequestedSizeForEveryWeight() {
    for size in sizes {
      assertSize(size, in: weights.map { CrowbarFont.uiFont(size: size, weight: $0) })
    }
  }

  func testHeadingFontKeepsTheRequestedSize() {
    for size in sizes {
      XCTAssertEqual(CrowbarFont.headingFont(size: size).pointSize, size)
    }
  }
}
