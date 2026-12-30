import UIKit
import XCTest

@testable import Crowbar

final class PictureBoxTests: XCTestCase {
  private struct Case {
    let name: String
    let types: Set<String>
    let kept: String?
  }

  func testAPictureOfAnotherTypeIsWrittenAsJPEG() throws {
    let folder = FileManager.default.temporaryDirectory
      .appendingPathComponent(UUID().uuidString, isDirectory: true)
    defer { try? FileManager.default.removeItem(at: folder) }
    let box = PickBox(folder: folder)
    let image = UIGraphicsImageRenderer(size: CGSize(width: 1, height: 1)).image { _ in }
    let photo = try XCTUnwrap(image.pngData())
    let cases = [
      Case(name: "mark.png", types: ["image/png", "image/jpeg"], kept: "mark.png"),
      Case(name: "mark.heic", types: ["image/png", "image/jpeg"], kept: "mark.jpeg"),
      Case(name: "mark", types: ["image/jpeg"], kept: "mark.jpeg"),
      Case(name: "mark.heic", types: ["image/png"], kept: nil),
    ]
    for item in cases {
      let file = URL(fileURLWithPath: try box.keep(photo, as: item.name).path)
      let kept = try? PictureBox(box: box, types: item.types).keep(file)
      XCTAssertEqual(kept?.name, item.kept)
      XCTAssertEqual(kept.map { item.types.contains($0.mime) }, item.kept.map { _ in true })
    }
    let broken = URL(fileURLWithPath: try box.keep(Data("no".utf8), as: "mark.heic").path)
    XCTAssertThrowsError(try PictureBox(box: box, types: ["image/jpeg"]).keep(broken))
  }
}
