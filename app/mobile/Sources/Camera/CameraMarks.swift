import UIKit

@MainActor
final class CameraMarks {
  private static let half: CGFloat = 0.5
  private static let corners = 4
  private static let arm: CGFloat = 38
  private static let round: CGFloat = 18
  private static let stroke: CGFloat = 3.5

  let shape = CAShapeLayer()

  init(in host: CALayer) {
    shape.fillColor = nil
    shape.lineWidth = Self.stroke
    host.addSublayer(shape)
  }

  func stand(
    in square: CGRect,
    ink: UIColor
  ) {
    shape.path = Self.path(in: square)
    shape.strokeColor = ink.cgColor
  }

  private static func path(in square: CGRect) -> CGPath {
    let marks = CGMutablePath()
    var turned = CGAffineTransform(translationX: square.midX, y: square.midY)
    for _ in 0..<corners {
      marks.addPath(corner(square.width * half), transform: turned)
      turned = turned.rotated(by: .pi * half)
    }
    return marks
  }

  private static func corner(_ reach: CGFloat) -> CGPath {
    let edge = stroke * half - reach
    let end = arm - reach
    let corner = CGMutablePath()
    corner.move(to: CGPoint(x: edge, y: end))
    corner.addArc(
      tangent1End: CGPoint(x: edge, y: edge),
      tangent2End: CGPoint(x: end, y: edge),
      radius: round - stroke * half
    )
    corner.addLine(to: CGPoint(x: end, y: edge))
    return corner
  }
}
