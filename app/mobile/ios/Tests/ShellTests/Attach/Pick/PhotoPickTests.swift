import PhotosUI
import XCTest

@testable import Crowbar

final class PhotoPickTests: XCTestCase {
  @MainActor
  func testSeveralPhotosCanBePickedAndNoneIsAnAnswerToo() async {
    let box = PickBox(folder: FileManager.default.temporaryDirectory)
    var wish = PHPickerConfiguration()
    wish.selectionLimit = 4
    let outcome = await withCheckedContinuation { done in
      let pick = PhotoPick(wish, keep: box.keep) { done.resume(returning: $0) }
      XCTAssertEqual(pick.controller.configuration.selectionLimit, 4)
      pick.picker(pick.controller, didFinishPicking: [])
    }
    XCTAssertEqual(outcome.files, [])
    XCTAssertEqual(outcome.failed, 0)
  }
}
