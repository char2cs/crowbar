import UIKit

final class CardPaper: UIView {
  private static let border: CGFloat = 1
  private static let sides: CGFloat = 2

  let wash = UIView()
  let grain = UIView()
  private var opacity: CGFloat = 0

  override init(frame: CGRect) {
    super.init(frame: frame)
    isUserInteractionEnabled = false
    addSubview(wash)
    addSubview(grain)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  static func inner(of picture: CGSize) -> CGRect {
    CGRect(
      x: border / picture.width,
      y: border / picture.height,
      width: (picture.width - border * sides) / picture.width,
      height: (picture.height - border * sides) / picture.height
    )
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    wash.frame = bounds
    grain.frame = bounds
  }

  func show(_ sheet: GroundLayer?) {
    paint(sheet?.fill)
    opacity = CGFloat(sheet?.grain?.opacity ?? 0)
    grain.backgroundColor = sheet?.grain.flatMap(Self.tiled)
  }

  func weigh(
    fill: CGFloat,
    grain share: CGFloat
  ) {
    wash.alpha = fill
    grain.alpha = opacity * share
  }

  private func paint(_ fill: GroundFill?) {
    wash.layer.contents = nil
    wash.backgroundColor = nil
    switch fill {
    case .solid(let color):
      wash.backgroundColor = color.ink
    case .wash(let png):
      guard let picture = Self.picture(png, scale: 1)?.cgImage else { return }
      wash.layer.contents = picture
      wash.layer.contentsRect = Self.inner(
        of: CGSize(width: picture.width, height: picture.height)
      )
    case nil:
      break
    }
  }

  private static func tiled(_ grain: Grain) -> UIColor? {
    picture(grain.tile, scale: CGFloat(grain.scale)).map(UIColor.init(patternImage:))
  }

  private static func picture(
    _ png: String,
    scale: CGFloat
  ) -> UIImage? {
    Data(base64Encoded: png).flatMap { UIImage(data: $0, scale: scale) }
  }
}
