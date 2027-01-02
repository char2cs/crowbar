import UIKit

final class RunningTileView: UILabel {
  static let side: CGFloat = 24
  private static let corner: CGFloat = 7
  private static let letters: CGFloat = 14
  private static let glyphs: CGFloat = 18
  private static let keyline: CGFloat = 0.125
  private static let half: CGFloat = 0.5

  let picture = UIImageView()
  private(set) var margin: CGFloat = 0

  init(
    _ tile: RunningTile,
    colors: Palette?,
    symbols: SymbolShelf
  ) {
    super.init(frame: CGRect(x: 0, y: 0, width: Self.side, height: Self.side))
    textAlignment = .center
    font = CrowbarFont.uiFont(size: Self.letters, weight: .semibold)
    layer.cornerRadius = Self.corner
    layer.masksToBounds = true
    backgroundColor = .clear
    picture.frame = bounds
    picture.contentMode = .scaleAspectFit
    addSubview(picture)
    draw(tile, colors: colors, symbols: symbols)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  private func draw(
    _ tile: RunningTile,
    colors: Palette?,
    symbols: SymbolShelf
  ) {
    switch tile {
    case .letter(let letter, let color):
      text = letter
      textColor = .white
      backgroundColor = color.ink
    case .emoji(let emoji):
      text = emoji
    case .symbol(let name, let tone):
      picture.image = symbols.image(.named(name), side: Self.glyphs)
      picture.contentMode = .center
      picture.tintColor = RunningRowView.ink(tone, in: colors)
      margin = (Self.side - Self.glyphs) * Self.half + Self.glyphs * Self.keyline
    case .file(let path):
      picture.image = UIImage(contentsOfFile: path)
    }
  }
}
