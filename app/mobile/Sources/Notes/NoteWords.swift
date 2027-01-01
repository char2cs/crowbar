import UIKit

final class NoteWords: UIView {
  private static let gap: CGFloat = 11
  private static let side: CGFloat = 15
  private static let trailing: CGFloat = 20
  private static let edge: CGFloat = 12
  private static let half: CGFloat = 0.5
  private static let lines = 6

  let mark: GlassMark
  let title = GlassText.word()
  let text = GlassText.plain()

  private var leading: CGFloat { Self.side + mark.intrinsicContentSize.width + Self.gap }

  init(_ strip: DotStrip?) {
    mark = GlassMark(strip)
    super.init(frame: .zero)
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    title.numberOfLines = 0
    text.numberOfLines = Self.lines
    for part in [mark, title, text] { addSubview(part) }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    let isFromRight = effectiveUserInterfaceLayoutDirection == .rightToLeft
    let width = bounds.width - leading - Self.trailing
    let left = isFromRight ? Self.trailing : leading
    let (above, below) = heights(in: width)
    var top = (bounds.height - above - below) * Self.half
    for (part, height) in [(title, above), (text, below)] {
      part.frame = CGRect(x: left, y: top, width: width, height: height)
      top += height
    }
    let size = mark.intrinsicContentSize
    let firstLine = (above > 0 ? title : text).font.lineHeight
    let start = isFromRight ? bounds.width - Self.side - size.width : Self.side
    let height = (bounds.height - above - below + firstLine - size.height) * Self.half
    mark.frame = CGRect(origin: CGPoint(x: start, y: height), size: size)
  }

  func show(_ note: Note) {
    title.text = note.title
    text.text = note.text
    draw(note.color)
    setNeedsLayout()
  }

  func height(in width: CGFloat) -> CGFloat {
    let (above, below) = heights(in: width - leading - Self.trailing)
    return (Self.edge + above + below + Self.edge).rounded(.up)
  }

  private func draw(_ color: Tint?) {
    guard let color else { return mark.turn() }
    mark.light(color.ink)
  }

  private func heights(in width: CGFloat) -> (title: CGFloat, text: CGFloat) {
    let room = CGSize(width: width, height: .greatestFiniteMagnitude)
    let above = title.text == nil ? 0 : title.sizeThatFits(room).height
    return (above, text.sizeThatFits(room).height)
  }
}
