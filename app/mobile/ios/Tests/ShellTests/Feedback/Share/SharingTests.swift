import UIKit
import XCTest

@testable import Crowbar

final class SharingTests: XCTestCase {
  @MainActor
  func testSharingAndLookingUpComeOverTheApp() throws {
    let request: ShareRequest = try Contract.read("requests", "share")
    let cases: [(ask: @MainActor (Sharing) -> Void, type: UIViewController.Type)] = [
      ({ $0.share(request) }, UIActivityViewController.self),
      ({ $0.lookUp("idempotent") }, UIReferenceLibraryViewController.self),
    ]
    for item in cases {
      let root = HandController()
      item.ask(Sharing(over: Covers(over: root, moves: HandController.moves), in: UIView()))
      XCTAssertEqual(root.shown.map { type(of: $0) == item.type }, true)
    }
  }
}
