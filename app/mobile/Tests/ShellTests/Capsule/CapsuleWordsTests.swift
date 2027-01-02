import UIKit
import XCTest

@testable import Crowbar

final class CapsuleWordsTests: XCTestCase {
  private struct Case {
    let name: String
    let size: UIContentSizeCategory
    let isBelow: Bool
  }

  private static let most: CGFloat = 360

  @MainActor
  func testTheWholeNameIsReadBesideTheWordOrBelowIt() throws {
    let cases = [
      Case(name: "Studio", size: .large, isBelow: false),
      Case(name: "The Virtual Machine of the Studio", size: .large, isBelow: true),
      Case(name: "Mia's Virtual Machine", size: .accessibilityExtraExtraExtraLarge, isBelow: true),
    ]
    for example in cases {
      let words = try words(of: example)
      let (word, name) = (words.word.frame, words.name.frame)
      XCTAssertEqual(name.minY >= word.maxY, example.isBelow, example.name)
      XCTAssertEqual(name.minX > word.maxX, !example.isBelow, example.name)
      let needed = words.name.sizeThatFits(
        CGSize(width: name.width, height: .greatestFiniteMagnitude)
      )
      XCTAssertGreaterThanOrEqual(name.height + 1, needed.height, example.name)
      XCTAssertLessThanOrEqual(name.maxX, words.bounds.width - 20 + 1, example.name)
      XCTAssertGreaterThanOrEqual(name.maxY + 1, needed.height, example.name)
      XCTAssertLessThanOrEqual(name.maxY, words.bounds.height, example.name)
      XCTAssertEqual(words.mark.frame.midY, word.midY, accuracy: 0.5, example.name)
    }
  }

  @MainActor
  func testTheWordsGrowPastTheOrdinarySizes() throws {
    let heights = try [
      UIContentSizeCategory.extraExtraExtraLarge, .accessibilityExtraExtraExtraLarge,
    ]
    .map { size in
      try words(of: Case(name: "Studio", size: size, isBelow: false)).word.frame.height
    }
    XCTAssertGreaterThan(heights[1], heights[0])
  }

  @MainActor
  private func words(of example: Case) throws -> CapsuleWords {
    let request: CapsuleRequest = try Contract.read("requests", "capsule")
    let stage = Stage.lit()
    let words = CapsuleWords(nil)
    stage.view.addSubview(words)
    stage.size(example.size)
    words.updateTraitsIfNeeded()
    words.show(
      CapsuleRequest(
        link: request.link,
        frame: request.frame,
        clip: request.clip,
        word: request.word,
        name: example.name,
        label: request.label
      )
    )
    words.frame = CGRect(origin: .zero, size: words.size(within: Self.most))
    words.layoutIfNeeded()
    return words
  }
}
