import SwiftUI
import XCTest

@testable import Crowbar

final class ThemeViewTests: XCTestCase {
  @MainActor
  private final class Room: NSObject, UISheetPresentationControllerDetentResolutionContext {
    let containerTraitCollection: UITraitCollection
    let maximumDetentValue = ThemeViewTests.full

    init(at textSize: UIContentSizeCategory) {
      containerTraitCollection = UITraitCollection(preferredContentSizeCategory: textSize)
    }
  }

  private static let width: CGFloat = 385
  private static let full: CGFloat = 800
  private static let cornerRoom: CGFloat = 24
  private static let sizes: [UIContentSizeCategory] = [
    .large, .accessibilityExtraExtraExtraLarge,
  ]

  @MainActor
  func testTheCanvasIsAsWideAsTheSheetAndTheRestFollowsUnderIt() throws {
    let theme: ThemeContent = try Contract.read("sheets", "theme")
    let cases = try Self.sizes.flatMap { textSize in
      [(textSize, try low(theme, at: textSize)), (textSize, Self.full)]
    }
    for (textSize, height) in cases {
      let window = host(theme, height: height, at: textSize)
      try assertCanvas(in: try Picture(of: window), "\(textSize.rawValue) at \(height)")
    }
  }

  @MainActor
  func testEveryPartIsInsideTheLowSheetWithColoursAndWithout() throws {
    let theme: ThemeContent = try Contract.read("sheets", "theme")
    let bare = ThemeContent(title: theme.title, scheme: theme.scheme, colors: nil)
    let cases = [theme, bare].flatMap { theme in Self.sizes.map { (theme, $0) } }
    for (theme, textSize) in cases {
      let window = host(theme, height: try low(theme, at: textSize), at: textSize)
      let list = try XCTUnwrap(scroller(under: window))
      let room = list.bounds.inset(by: list.adjustedContentInset).height
      XCTAssertGreaterThan(list.contentSize.height, 0)
      XCTAssertLessThanOrEqual(list.contentSize.height.rounded(.down), room)
    }
  }

  @MainActor
  private func assertCanvas(
    in picture: Picture,
    _ sheet: String
  ) throws {
    let column = Int(Spacing.large + Self.cornerRoom)
    let down = try XCTUnwrap(picture.longestRun(down: column), sheet)
    let across = try XCTUnwrap(picture.longestRun(across: down.lowerBound + down.count / 4), sheet)
    let width = Self.width - Spacing.large - Spacing.large
    XCTAssertEqual(CGFloat(across.lowerBound), Spacing.large, accuracy: 1, sheet)
    XCTAssertEqual(CGFloat(across.count), width, accuracy: 1, sheet)
    XCTAssertEqual(CGFloat(down.count), width / DotField.shape, accuracy: 2, sheet)
    let next = try XCTUnwrap(picture.firstDrawnLine(from: down.upperBound + 2), sheet)
    let gap = CGFloat(next - down.upperBound)
    XCTAssertGreaterThanOrEqual(gap, Spacing.medium - 1, sheet)
    XCTAssertLessThan(gap, Spacing.medium + Metric.tapTarget / 2, sheet)
  }

  @MainActor
  private func low(
    _ theme: ThemeContent,
    at textSize: UIContentSizeCategory
  ) throws -> CGFloat {
    let controller = UIViewController()
    SheetStyle.low.dress(controller, showing: view(theme))
    let detent = try XCTUnwrap(controller.sheetPresentationController?.detents.first)
    return try XCTUnwrap(detent.resolvedValue(in: Room(at: textSize)))
  }

  @MainActor
  private func view(_ theme: ThemeContent) -> SheetView {
    let model = SheetModel(.theme(theme), say: { _ in }, pick: { _ in }, close: {})
    return SheetView(model: model, art: SheetArt(look: Look(), symbols: SymbolShelf(.main)))
  }

  @MainActor
  private func host(
    _ theme: ThemeContent,
    height: CGFloat,
    at textSize: UIContentSizeCategory
  ) -> UIWindow {
    let window = UIWindow(frame: CGRect(x: 0, y: 0, width: Self.width, height: height))
    window.traitOverrides.preferredContentSizeCategory = textSize
    window.rootViewController = UIHostingController(rootView: view(theme))
    window.isHidden = false
    window.updateTraitsIfNeeded()
    window.layoutIfNeeded()
    return window
  }

  @MainActor
  private func scroller(under view: UIView) -> UIScrollView? {
    view as? UIScrollView ?? view.subviews.lazy.compactMap { self.scroller(under: $0) }.first
  }
}
