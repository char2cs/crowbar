import UIKit

final class CapsuleWords: UIView {
  private static let gap: CGFloat = 11
  private static let leading: CGFloat = 15
  private static let trailing: CGFloat = 20
  private static let half: CGFloat = 0.5

  let mark: GlassMark
  let word = GlassText.word()
  let name = GlassText.name()

  init(_ strip: DotStrip?) {
    mark = GlassMark(strip)
    super.init(frame: .zero)
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    for part in [mark, word, name] { addSubview(part) }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    let isFromRight = effectiveUserInterfaceLayoutDirection == .rightToLeft
    var left = Self.leading
    for part in [mark, word, name] {
      let size = part.intrinsicContentSize
      let room = max(0, bounds.width - Self.trailing - left)
      let width = part === name ? min(size.width, room) : size.width
      let start = isFromRight ? bounds.width - left - width : left
      part.frame = CGRect(
        x: start,
        y: (bounds.height - size.height) * Self.half,
        width: width,
        height: size.height
      )
      left += width + Self.gap
    }
  }

  func show(_ request: CapsuleRequest) {
    word.text = request.word
    name.text = request.name
    draw(request.link)
    setNeedsLayout()
  }

  func width(within most: CGFloat) -> CGFloat {
    let parts = [mark, word, name].map(\.intrinsicContentSize.width)
    let gaps = Self.gap * CGFloat(parts.count - 1)
    return min(most, parts.reduce(Self.leading + gaps + Self.trailing, +).rounded(.up))
  }

  private func draw(_ link: CapsuleLink) {
    switch link {
    case .reconnecting: mark.turn()
    case .connected: mark.light(UIColor(named: "Moss"))
    }
  }
}
