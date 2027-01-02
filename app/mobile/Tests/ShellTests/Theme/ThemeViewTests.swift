import SwiftUI
import XCTest

@testable import Crowbar

final class ThemeViewTests: XCTestCase {
  private static let cornerRoom: CGFloat = 24
  private static let sizes: [UIContentSizeCategory] = [
    .large, .accessibilityExtraExtraExtraLarge,
  ]

  @MainActor
  func testTheCanvasIsAsWideAsTheSheetAndTheRestFollowsUnderIt() async throws {
    let theme: ThemeContent = try Contract.read("sheets", "theme")
    let poses = Self.sizes.flatMap { textSize in
      OpenSheet.Height.allCases.map { OpenSheet.Pose(height: $0, textSize: textSize) }
    }
    for pose in poses {
      let sheet = try await OpenSheet.open(.theme(theme), wearing: Look(), in: pose)
      defer { sheet.close() }
      let picture = try Picture(of: sheet.view)
      let shown = XCTAttachment(image: picture.image)
      shown.name = "\(pose)"
      add(shown)
      try assertCanvas(in: picture, "\(pose): \(picture.summary)")
    }
  }

  @MainActor
  func testTheLowSheetIsAsHighAsItsPartsWithColoursAndWithout() async throws {
    let theme: ThemeContent = try Contract.read("sheets", "theme")
    let bare = ThemeContent(title: theme.title, scheme: theme.scheme, colors: nil)
    let cases = [theme, bare].flatMap { theme in Self.sizes.map { (theme, $0) } }
    for (theme, textSize) in cases {
      let pose = OpenSheet.Pose(height: .lowest, textSize: textSize)
      let sheet = try await OpenSheet.open(.theme(theme), wearing: Look(), in: pose)
      defer { sheet.close() }
      let kind = theme.colors == nil ? "without colours" : "with colours"
      let list = try XCTUnwrap(sheet.scroller, "\(kind), \(pose)")
      assertHoldsNoMoreAndNoLess(list, "\(kind), \(pose), sheet \(sheet.view.bounds.size)")
    }
  }

  @MainActor
  private func assertHoldsNoMoreAndNoLess(
    _ list: UIScrollView,
    _ sheet: String
  ) {
    let insets = list.adjustedContentInset
    let room = list.bounds.inset(by: insets).height
    let words = "\(sheet), list \(list.bounds.size), insets \(insets)"
    XCTAssertGreaterThan(list.contentSize.height, 0, words)
    XCTAssertLessThanOrEqual(list.contentSize.height.rounded(.down), room, words)
    XCTAssertEqual(list.contentSize.height, room, accuracy: 1, "\(words): room is left over")
  }

  @MainActor
  private func assertCanvas(
    in picture: Picture,
    _ sheet: String
  ) throws {
    let column = Int(picture.image.size.width - Spacing.large - Self.cornerRoom)
    let down = try XCTUnwrap(picture.longestRun(down: column), sheet)
    let across = try XCTUnwrap(picture.longestRun(across: down.lowerBound + down.count / 4), sheet)
    let width = picture.image.size.width - Spacing.large - Spacing.large
    XCTAssertEqual(CGFloat(across.lowerBound), Spacing.large, accuracy: 1, sheet)
    XCTAssertEqual(CGFloat(across.count), width, accuracy: 2, sheet)
    XCTAssertEqual(CGFloat(down.count), width / DotField.shape, accuracy: 2, sheet)
    let next = try XCTUnwrap(picture.firstDrawnLine(from: down.upperBound + 2), sheet)
    let gap = CGFloat(next - down.upperBound)
    XCTAssertGreaterThanOrEqual(gap, Spacing.medium - 1, sheet)
    XCTAssertLessThan(gap, Spacing.medium + Metric.tapTarget / 2, sheet)
  }
}
