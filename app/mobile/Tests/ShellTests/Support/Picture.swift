import UIKit
import XCTest

@MainActor
struct Picture {
  private static let edge = 2
  private static let pixelBytes = 4
  private static let colors = 3
  private static let apart = 3

  private let bytes: [UInt8]
  private let line: Int
  private let isBlueFirst: Bool
  private let width: Int
  private let height: Int
  private let middle: Int

  var ground: [CGFloat] {
    let parts = color(column: Self.edge, row: middle).map { CGFloat($0) / CGFloat(UInt8.max) }
    return isBlueFirst ? parts.reversed() : parts
  }

  init(of window: UIWindow) throws {
    let format = UIGraphicsImageRendererFormat()
    format.scale = 1
    format.preferredRange = .standard
    let picture = UIGraphicsImageRenderer(bounds: window.bounds, format: format)
      .image { _ in window.drawHierarchy(in: window.bounds, afterScreenUpdates: true) }
    let drawn = try XCTUnwrap(picture.cgImage)
    bytes = Array(try XCTUnwrap(drawn.dataProvider?.data as Data?))
    line = drawn.bytesPerRow
    isBlueFirst = drawn.bitmapInfo.contains(.byteOrder32Little)
    width = drawn.width
    height = drawn.height
    middle = Int(window.bounds.midY)
  }

  func longestRun(down column: Int) -> Range<Int>? {
    longest((0..<height).filter { isDrawn(column: column, row: $0) })
  }

  func longestRun(across row: Int) -> Range<Int>? {
    longest((0..<width).filter { isDrawn(column: $0, row: row) })
  }

  func firstDrawnLine(from start: Int) -> Int? {
    (start..<height).first { row in (0..<width).contains { isDrawn(column: $0, row: row) } }
  }

  private func longest(_ places: [Int]) -> Range<Int>? {
    let runs = places.reduce(into: [Range<Int>]()) { runs, place in
      let start = runs.last.flatMap { $0.upperBound == place ? $0.lowerBound : nil }
      if start != nil { runs.removeLast() }
      runs.append((start ?? place)..<(place + 1))
    }
    return runs.max { $0.count < $1.count }
  }

  private func isDrawn(
    column: Int,
    row: Int
  ) -> Bool {
    let ground = color(column: Self.edge, row: middle)
    let found = color(column: column, row: row)
    return zip(found, ground).contains { abs(Int($0) - Int($1)) > Self.apart }
  }

  private func color(
    column: Int,
    row: Int
  ) -> ArraySlice<UInt8> {
    let start = row * line + column * Self.pixelBytes
    return bytes[start..<(start + Self.colors)]
  }
}
