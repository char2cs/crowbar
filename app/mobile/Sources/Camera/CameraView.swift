import UIKit

final class CameraView: UIView {
  private static let seconds = 0.2

  let preview: CameraPreview
  let marks: CameraMarks

  init(in host: UIView) {
    let drawn = CALayer()
    preview = CameraPreview(in: drawn)
    marks = CameraMarks(in: drawn)
    super.init(frame: .zero)
    layer.addSublayer(drawn)
    isHidden = true
    isUserInteractionEnabled = false
    clipsToBounds = true
    host.addSubview(self)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func follow(_ request: CameraRequest) {
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    frame = request.frame.rect
    layer.cornerRadius = request.corner
    preview.picture.frame = bounds
    let square = request.target.rect.offsetBy(dx: -frame.minX, dy: -frame.minY)
    marks.stand(in: square, ink: request.ink.ink)
    CATransaction.commit()
  }

  func appear() {
    isHidden = false
    alpha = 0
    UIView.animate(withDuration: Self.seconds) { self.alpha = 1 }
  }

  func disappear() {
    isHidden = true
  }
}
