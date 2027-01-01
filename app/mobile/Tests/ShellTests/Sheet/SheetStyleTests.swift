import UIKit
import XCTest

@testable import Crowbar

final class SheetStyleTests: XCTestCase {
  private struct Case {
    let style: SheetStyle
    let heights: Int
    let dims: Bool
  }

  @MainActor
  func testAStyleSaysHowHighASheetIsAndWhetherThePageBehindItIsDimmed() throws {
    let cases = [
      Case(style: .half, heights: 2, dims: true),
      Case(style: .fitting, heights: 2, dims: true),
      Case(style: .full, heights: 1, dims: true),
      Case(style: .clear, heights: 2, dims: false),
    ]
    let model = SheetModel(
      try Contract.read("sheets", "add"),
      say: { _ in },
      pick: { _ in },
      close: {}
    )
    let art = SheetArt(look: Look(), symbols: SymbolShelf(.main))
    let view = SheetView(model: model, art: art)
    for item in cases {
      let controller = UIViewController()
      item.style.dress(controller, showing: view)
      let sheet = controller.sheetPresentationController
      XCTAssertEqual(controller.modalPresentationStyle, .formSheet)
      XCTAssertEqual(sheet?.detents.count, item.heights)
      XCTAssertEqual(sheet?.largestUndimmedDetentIdentifier == nil, item.dims)
      XCTAssertEqual(controller.view.backgroundColor == .clear, !item.dims)
    }
  }
}
