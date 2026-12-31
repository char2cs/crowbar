import UIKit
import XCTest

@testable import Crowbar

final class FilePickTests: XCTestCase {
  private struct Case {
    let urls: [URL]
    let kept: Int
    let failed: Int
  }

  @MainActor
  func testTheFilesThatCanBeReadAreKeptAndTheOthersCounted() throws {
    let folder = FileManager.default.temporaryDirectory
      .appendingPathComponent(UUID().uuidString, isDirectory: true)
    defer { try? FileManager.default.removeItem(at: folder) }
    let box = PickBox(folder: folder)
    let there = URL(fileURLWithPath: try box.keep(Data("one".utf8), as: "note.txt").path)
    let gone = folder.appendingPathComponent("gone.txt")
    let cases = [
      Case(urls: [there], kept: 1, failed: 0),
      Case(urls: [there, gone], kept: 1, failed: 1),
      Case(urls: [gone], kept: 0, failed: 1),
    ]
    for item in cases {
      var outcomes: [PickOutcome] = []
      let pick = FilePick(into: box) { outcomes.append($0) }
      pick.documentPicker(pick.controller, didPickDocumentsAt: item.urls)
      XCTAssertTrue(pick.controller.allowsMultipleSelection)
      XCTAssertEqual(outcomes.map(\.files.count), [item.kept])
      XCTAssertEqual(outcomes.map(\.failed), [item.failed])
    }
  }
}
