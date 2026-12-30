import SwiftUI
import XCTest

@testable import Crowbar

final class PathReaderTests: XCTestCase {
  func testEachCommandDrawsFromWhereTheLastOneEnded() {
    let cases: [(String, Path)] = [
      ("M1 2L3 4", drawn { $0.addLine(to: CGPoint(x: 3, y: 4)) }),
      ("M1 2 3 4", drawn { $0.addLine(to: CGPoint(x: 3, y: 4)) }),
      ("m1 2l2 2", drawn { $0.addLine(to: CGPoint(x: 3, y: 4)) }),
      ("M1 2H5", drawn { $0.addLine(to: CGPoint(x: 5, y: 2)) }),
      ("M1 2h5", drawn { $0.addLine(to: CGPoint(x: 6, y: 2)) }),
      ("M1 2V5", drawn { $0.addLine(to: CGPoint(x: 1, y: 5)) }),
      ("M1 2v5", drawn { $0.addLine(to: CGPoint(x: 1, y: 7)) }),
      (
        "M1 2q1 1 2 0",
        drawn { $0.addQuadCurve(to: CGPoint(x: 3, y: 2), control: CGPoint(x: 2, y: 3)) }
      ),
      (
        "M1 2L3 4Z",
        drawn {
          $0.addLine(to: CGPoint(x: 3, y: 4))
          $0.closeSubpath()
        }
      ),
      ("M1 2A0 0 0 0 1 3 4", drawn { $0.addLine(to: CGPoint(x: 3, y: 4)) }),
    ]
    for (text, path) in cases {
      XCTAssertEqual(PathReader.path(text).description, path.description, text)
    }
  }

  func testASmoothCurveMirrorsTheHandleBeforeIt() {
    let path = drawn { path in
      path.addCurve(
        to: CGPoint(x: 4, y: 2),
        control1: CGPoint(x: 2, y: 4),
        control2: CGPoint(x: 3, y: 4)
      )
      path.addCurve(
        to: CGPoint(x: 7, y: 2),
        control1: CGPoint(x: 5, y: 0),
        control2: CGPoint(x: 6, y: 0)
      )
    }
    let text = "M1 2C2 4 3 4 4 2S6 0 7 2"
    XCTAssertEqual(PathReader.path(text).description, path.description)
  }

  private func drawn(_ draw: (inout Path) -> Void) -> Path {
    var path = Path()
    path.move(to: CGPoint(x: 1, y: 2))
    draw(&path)
    return path
  }
}
