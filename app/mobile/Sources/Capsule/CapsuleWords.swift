import UIKit

final class CapsuleWords: UIView {
  private static let gap: CGFloat = 11
  private static let leading: CGFloat = 15
  private static let trailing: CGFloat = 20
  private static let edge: CGFloat = 10
  private static let half: CGFloat = 0.5
  private static let smallest: CGFloat = 0.5
  private static let largest = UIContentSizeCategory.accessibilityExtraLarge

  let mark: GlassMark
  let word = GlassText.word()
  let name = GlassText.name()

  private var beside: CGFloat { Self.leading + mark.intrinsicContentSize.width + Self.gap }

  init(_ strip: DotStrip?) {
    mark = GlassMark(strip)
    super.init(frame: .zero)
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    word.adjustsFontSizeToFitWidth = true
    word.minimumScaleFactor = Self.smallest
    name.numberOfLines = 0
    for text in [word, name] { text.maximumContentSizeCategory = Self.largest }
    for part in [mark, word, name] { addSubview(part) }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    let isFromRight = effectiveUserInterfaceLayoutDirection == .rightToLeft
    let places = widthInOneLine <= bounds.width ? inOneLine : nameBelow
    for (part, place) in zip([mark, word, name], places) {
      let left = isFromRight ? bounds.width - place.maxX : place.minX
      part.frame = CGRect(origin: CGPoint(x: left, y: place.minY), size: place.size)
    }
  }

  func show(_ request: CapsuleRequest) {
    word.text = request.word
    name.text = request.name
    draw(request.link)
    setNeedsLayout()
  }

  func size(within most: CGFloat) -> CGSize {
    let line = word.intrinsicContentSize
    guard widthInOneLine > most else {
      let height = max(line.height, sizeOfName(in: .greatestFiniteMagnitude).height)
      return CGSize(width: widthInOneLine, height: (height + Self.edge + Self.edge).rounded(.up))
    }
    let below = sizeOfName(in: room(within: most))
    let width = beside + max(line.width, below.width) + Self.trailing
    let height = Self.edge + line.height + below.height + Self.edge
    return CGSize(width: min(most, width.rounded(.up)), height: height.rounded(.up))
  }

  private var widthInOneLine: CGFloat {
    let name = sizeOfName(in: .greatestFiniteMagnitude).width
    let words = word.intrinsicContentSize.width + Self.gap + name
    return (beside + words + Self.trailing).rounded(.up)
  }

  private var inOneLine: [CGRect] {
    let name = sizeOfName(in: .greatestFiniteMagnitude)
    var left = Self.leading
    return [mark.intrinsicContentSize, word.intrinsicContentSize, name]
      .map { size in
        let top = (bounds.height - size.height) * Self.half
        let place = CGRect(origin: CGPoint(x: left, y: top), size: size)
        left = place.maxX + Self.gap
        return place
      }
  }

  private var nameBelow: [CGRect] {
    let room = room(within: bounds.width)
    let (side, line) = (mark.intrinsicContentSize, word.intrinsicContentSize)
    let below = sizeOfName(in: room)
    let top = (bounds.height - line.height - below.height) * Self.half
    let middle = top + (line.height - side.height) * Self.half
    return [
      CGRect(origin: CGPoint(x: Self.leading, y: middle), size: side),
      CGRect(x: beside, y: top, width: min(line.width, room), height: line.height),
      CGRect(origin: CGPoint(x: beside, y: top + line.height), size: below),
    ]
  }

  private func room(within most: CGFloat) -> CGFloat {
    max(0, most - beside - Self.trailing)
  }

  private func sizeOfName(in width: CGFloat) -> CGSize {
    name.sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude))
  }

  private func draw(_ link: CapsuleLink) {
    switch link {
    case .reconnecting: mark.turn()
    case .connected: mark.light(UIColor(named: "Moss"))
    }
  }
}
