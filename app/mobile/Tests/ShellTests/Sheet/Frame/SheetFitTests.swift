import SwiftUI
import XCTest

@testable import Crowbar

final class SheetFitTests: XCTestCase {
  private static let manyChanges = 20
  private static let patience: TimeInterval = 10

  @MainActor
  func testTheAddSheetChangesItsHeightOnceForEachContentAndShowsAllOfIt() async throws {
    let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
    let window = UIWindow(windowScene: try XCTUnwrap(scenes.first))
    let root = UIViewController()
    window.rootViewController = root
    window.makeKeyAndVisible()
    let watch = try DetentWatch(upTo: Self.manyChanges)
    defer { watch.stop() }
    let arrived = expectation(description: "The sheet is open")
    let sheets = sheets(over: Covers(over: root, moves: moves { arrived.fulfill() }))
    sheets.show(SheetRequest(id: "add", sheet: .add(add(files: 0))))
    await fulfillment(of: [arrived], timeout: Self.patience)
    window.layoutIfNeeded()
    XCTAssertLessThanOrEqual(watch.changes, 1)
    try assertShowsAll(of: root.presentedViewController)
    for files in 1...3 {
      let before = watch.changes
      sheets.change(SheetRequest(id: "add", sheet: .add(add(files: files))))
      window.layoutIfNeeded()
      XCTAssertEqual(watch.changes - before, 1)
      try assertShowsAll(of: root.presentedViewController)
    }
  }

  @MainActor
  private func assertShowsAll(of sheet: UIViewController?) throws {
    let list = try XCTUnwrap(sheet.flatMap { scroller(under: $0.view) })
    let room = list.bounds.inset(by: list.adjustedContentInset).height
    XCTAssertGreaterThan(list.contentSize.height, 0)
    XCTAssertLessThanOrEqual(list.contentSize.height.rounded(.down), room)
  }

  @MainActor
  private func scroller(under view: UIView) -> UIScrollView? {
    view as? UIScrollView ?? view.subviews.lazy.compactMap { self.scroller(under: $0) }.first
  }

  @MainActor
  private func moves(_ arrived: @escaping CoverMoves.Done) -> CoverMoves {
    let animated = CoverMoves.animated
    return CoverMoves(
      present: { [self] in animated.present($0, $1, both($2, arrived)) },
      dismiss: animated.dismiss,
      wait: animated.wait,
      next: { $0() }
    )
  }

  @MainActor
  private func both(
    _ first: @escaping CoverMoves.Done,
    _ second: @escaping CoverMoves.Done
  ) -> CoverMoves.Done {
    {
      first()
      second()
    }
  }

  @MainActor
  private func sheets(over covers: Covers) -> Sheets {
    let rust = Rust()
    return Sheets(
      over: covers,
      art: SheetArt(look: Look(), symbols: SymbolShelf(.main)),
      picks: Picks(over: covers, say: rust.say),
      say: rust.say
    )
  }

  private func add(files: Int) -> AddContent {
    let sources = ["Camera", "Photo library", "File from this phone", "Command"]
    return AddContent(
      title: "Add",
      note: "Pictures, PDFs and text files. A picture can be 5 MB, any other file 10 MB.",
      sources: sources.map { AddSource(id: $0, title: $0, icon: nil, opens: .nothing) },
      files: (0..<files)
        .map { AddFile(id: "\($0)", name: "\($0).txt", detail: "2 KB", state: .done) },
      hint: "Choose a file first",
      attach: ActionButton(id: "attach", title: "Attach files", role: .main, enabled: false)
    )
  }
}
