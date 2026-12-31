import PhotosUI
import UIKit
import XCTest

@testable import Crowbar

final class PicksTests: XCTestCase {
  @MainActor
  func testPhotosAndFilesOpenThePickerOfThePhone() {
    let cases: [(AddSource.Opens, UIViewController.Type)] = [
      (.photos, PHPickerViewController.self), (.files, UIDocumentPickerViewController.self),
    ]
    for (opens, picker) in cases {
      let (root, rust) = (HandController(), Rust())
      open(opens, over: root, rust)
      XCTAssertEqual(root.shown.map { type(of: $0) == picker }, true)
      XCTAssertEqual(rust.told, [])
    }
  }

  @MainActor
  func testASourceThatOpensNothingIsForRust() {
    let (root, rust) = (HandController(), Rust())
    open(.nothing, over: root, rust)
    XCTAssertNil(root.shown)
    XCTAssertEqual(rust.told, [.addFrom(source: "one")])
  }

  @MainActor
  func testAPictureIsAskedForOnceAndAgainOnlyAfterThePersonCancelled() async throws {
    let (root, rust) = (UIViewController(), Rust())
    var opened: [UIViewController] = []
    let moves = CoverMoves(
      present: { controller, _, done in
        opened.append(controller)
        done()
      },
      dismiss: { _, done in done() },
      wait: { _, _ in false },
      next: { $0() }
    )
    let picks = Picks(over: Covers(over: root, moves: moves), say: rust.say)
    let request = PictureRequest(id: "space", types: ["image/png"], maxBytes: 1)
    picks.open(request)
    picks.open(request)
    XCTAssertEqual(opened.count, 1)
    let picker = try XCTUnwrap(opened.first as? PHPickerViewController)
    XCTAssertEqual(picker.configuration.selectionLimit, 1)
    XCTAssertEqual(picker.configuration.filter, .images)
    picker.delegate?.picker(picker, didFinishPicking: [])
    await Task {}.value
    picks.open(request)
    XCTAssertEqual(opened.count, 2)
    XCTAssertTrue(opened.last is PHPickerViewController)
    XCTAssertEqual(rust.told, [.closed(id: "space")])
  }

  @MainActor
  func testAPickerThatAFingerClosedWhileItLoadsAddsNothingAndLeavesTheNextOneOpen() async throws {
    let (root, rust) = (HandController(), Rust())
    let covers = Covers(over: root, moves: HandController.moves)
    let picks = Picks(over: covers, say: rust.say)
    let request = PictureRequest(id: "space", types: ["image/png"], maxBytes: 1)
    picks.open(request)
    root.arrive()
    let first = try XCTUnwrap(root.shown as? PHPickerViewController)
    let pick = try XCTUnwrap(first.delegate as? PhotoPick)
    pick.load([NSItemProvider()])
    root.lose()
    covers.leave(first)
    picks.open(request)
    await Task {}.value
    let second = try XCTUnwrap(root.shown as? PHPickerViewController)
    XCTAssertNotIdentical(second, first)
    XCTAssertNotNil(second.delegate)
    XCTAssertEqual(rust.told, [.closed(id: "space")])
  }

  @MainActor
  func testAPickerThatIOSBringsLaterStillAnswers() throws {
    let picture = PictureRequest(id: "space", types: ["image/png"], maxBytes: 1)
    let asks: [@MainActor (Picks) -> Void] = [
      { $0.open(picture) }, { $0.open(self.source(.photos)) }, { $0.open(self.source(.files)) },
    ]
    for (ask, stays) in asks.flatMap({ [($0, true), ($0, false)] }) {
      let (root, sheet, rust) = (HandController(), HandController(), Rust())
      let covers = Covers(over: root, moves: HandController.moves)
      covers.put(sheet) {}
      root.arrive()
      if !stays { root.lose() }
      if !stays { covers.leave(sheet) }
      let top = stays ? sheet : root
      top.queues = true
      let picks = Picks(over: covers, say: rust.say)
      ask(picks)
      XCTAssertNil(top.shown)
      top.arrive()
      let shown = try XCTUnwrap(top.shown)
      let photos = (shown as? PHPickerViewController)?.delegate
      let files = (shown as? UIDocumentPickerViewController)?.delegate
      XCTAssertTrue(photos != nil || files != nil)
      XCTAssertEqual(rust.told, [])
      withExtendedLifetime(picks) {}
    }
  }

  @MainActor
  func testWhatAnEarlierRunPickedIsGone() throws {
    let folder = FileManager.default.temporaryDirectory
      .appendingPathComponent("picked", isDirectory: true)
    let left = try PickBox(folder: folder).keep(Data("one".utf8), as: "note.txt")
    let picks = Picks(over: Covers(over: UIViewController()), say: { _ in })
    XCTAssertFalse(FileManager.default.fileExists(atPath: left.path))
    let next = try PickBox(folder: folder).keep(Data("two".utf8), as: "note.txt")
    picks.drop([next.path])
    XCTAssertFalse(FileManager.default.fileExists(atPath: next.path))
  }

  @MainActor
  private func open(
    _ opens: AddSource.Opens,
    over root: HandController,
    _ rust: Rust
  ) {
    let picks = Picks(over: Covers(over: root, moves: HandController.moves), say: rust.say)
    picks.open(source(opens))
  }

  private func source(_ opens: AddSource.Opens) -> AddSource {
    AddSource(id: "one", title: "One", icon: nil, opens: opens)
  }
}
