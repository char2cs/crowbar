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
  func testAPictureIsOneImageAndNothingIsToldWhenThePersonCancels() async throws {
    let (root, rust) = (HandController(), Rust())
    let picks = Picks(over: Covers(over: root, moves: HandController.moves), say: rust.say)
    picks.open(PictureRequest(id: "space", types: ["image/png"]))
    let picker = try XCTUnwrap(root.shown as? PHPickerViewController)
    XCTAssertEqual(picker.configuration.selectionLimit, 1)
    XCTAssertEqual(picker.configuration.filter, .images)
    root.arrive()
    picks.open(PictureRequest(id: "second", types: []))
    let answer = try XCTUnwrap(picker.delegate)
    root.lose()
    answer.picker(picker, didFinishPicking: [])
    await Task {}.value
    XCTAssertNil(picker.delegate)
    XCTAssertEqual(rust.told, [])
  }

  @MainActor
  private func open(
    _ opens: AddSource.Opens,
    over root: HandController,
    _ rust: Rust
  ) {
    let picks = Picks(over: Covers(over: root, moves: HandController.moves), say: rust.say)
    picks.open(AddSource(id: "one", title: "One", icon: nil, opens: opens))
  }
}
