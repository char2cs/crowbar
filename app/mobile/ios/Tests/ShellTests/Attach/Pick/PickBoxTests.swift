import UIKit
import XCTest

@testable import Crowbar

final class PickBoxTests: XCTestCase {
  func testTwoFilesOfOneNameAreKeptApartWithTheirTypeAndSize() throws {
    let folder = FileManager.default.temporaryDirectory
      .appendingPathComponent(UUID().uuidString, isDirectory: true)
    defer { try? FileManager.default.removeItem(at: folder) }
    let box = PickBox(folder: folder.appendingPathComponent("kept", isDirectory: true))
    let first = try box.keep(Data("one".utf8), as: "note.txt")
    let second = try box.keep(URL(fileURLWithPath: first.path))
    let image = UIGraphicsImageRenderer(size: CGSize(width: 1, height: 1)).image { _ in }
    XCTAssertEqual(try box.keep(image, as: "photo.jpg").mime, "image/jpeg")
    let unknown = try box.keep(Data(), as: "note")
    XCTAssertNotEqual(first.path, second.path)
    let cases = [
      (first, "note.txt", "text/plain", 3),
      (second, "note.txt", "text/plain", 3),
      (unknown, "note", "application/octet-stream", 0),
    ]
    for (file, name, mime, bytes) in cases {
      XCTAssertEqual(file.name, name)
      XCTAssertEqual(file.mime, mime)
      XCTAssertEqual(file.bytes, bytes)
      XCTAssertTrue(FileManager.default.fileExists(atPath: file.path))
    }
  }
}
