import UIKit
import XCTest

@testable import Crowbar

final class CameraPickTests: XCTestCase {
  private struct Case {
    let info: [UIImagePickerController.InfoKey: Any]
    let kept: Int
    let failed: Int
  }

  @MainActor
  func testAPhotoIsKeptAsAFileAndAnythingElseIsCounted() throws {
    guard UIImagePickerController.isSourceTypeAvailable(.camera) else {
      throw XCTSkip("There is no camera here")
    }
    let folder = FileManager.default.temporaryDirectory
      .appendingPathComponent(UUID().uuidString, isDirectory: true)
    defer { try? FileManager.default.removeItem(at: folder) }
    let image = UIGraphicsImageRenderer(size: CGSize(width: 1, height: 1)).image { _ in }
    let cases = [
      Case(info: [.originalImage: image], kept: 1, failed: 0),
      Case(info: [:], kept: 0, failed: 1),
    ]
    for item in cases {
      var outcomes: [PickOutcome] = []
      let pick = CameraPick(into: PickBox(folder: folder)) { outcomes.append($0) }
      pick.imagePickerController(pick.controller, didFinishPickingMediaWithInfo: item.info)
      XCTAssertEqual(outcomes.map(\.files.count), [item.kept])
      XCTAssertEqual(outcomes.map(\.failed), [item.failed])
    }
  }
}
