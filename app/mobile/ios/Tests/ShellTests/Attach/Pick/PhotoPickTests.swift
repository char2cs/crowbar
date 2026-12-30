import PhotosUI
import XCTest

@testable import Crowbar

final class PhotoPickTests: XCTestCase {
  @MainActor
  func testSeveralPhotosCanBePickedAndNoneIsAnAnswerToo() async {
    let box = PickBox(folder: FileManager.default.temporaryDirectory)
    let outcome = await withCheckedContinuation { done in
      let pick = PhotoPick(into: box) { done.resume(returning: $0.files.count + $0.failed) }
      XCTAssertEqual(pick.controller.configuration.selectionLimit, 0)
      pick.picker(pick.controller, didFinishPicking: [])
    }
    XCTAssertEqual(outcome, 0)
  }
}
