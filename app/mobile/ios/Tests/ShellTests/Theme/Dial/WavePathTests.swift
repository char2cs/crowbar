import SwiftUI
import XCTest

@testable import Crowbar

final class WavePathTests: XCTestCase {
  func testTheWaveRunsAcrossAndRisesWithItsHeight() throws {
    let rect = CGRect(x: 0, y: 0, width: 240, height: 64)
    let heights = [0.0, 0.5, 1]
      .map { height in
        let path = WavePath(height: height).path(in: rect)
        XCTAssertEqual(path.currentPoint, CGPoint(x: 240, y: 32))
        return path.boundingRect.height
      }
    XCTAssertEqual(heights.first, 0)
    XCTAssertEqual(heights, heights.sorted())
    var wave = WavePath(height: 0)
    wave.animatableData = 1
    XCTAssertEqual(wave.height, 1)
  }
}
