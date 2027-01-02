import SwiftUI
import XCTest

@testable import Crowbar

final class TextureKnobTests: XCTestCase {
  private static let narrow: CGFloat = 40

  @MainActor
  func testItsWordIsWholeAtEveryTextSize() throws {
    let content: ThemeContent = try Contract.read("sheets", "theme")
    let colors = try XCTUnwrap(content.colors)
    for textSize in [DynamicTypeSize.large, .accessibility5] {
      let word = size(of: Text(colors.textureTitle).crowbarUI(.caption).fixedSize(), at: textSize)
      let knob = TextureKnob(colors: colors) { _ in }.environment(Look())
      XCTAssertGreaterThan(word.width, 0)
      XCTAssertGreaterThanOrEqual(size(of: knob, at: textSize).width, word.width)
    }
  }

  @MainActor
  private func size(
    of view: some View,
    at textSize: DynamicTypeSize
  ) -> CGSize {
    let room = CGSize(width: Self.narrow, height: .greatestFiniteMagnitude)
    return UIHostingController(rootView: view.dynamicTypeSize(textSize)).sizeThatFits(in: room)
  }
}
