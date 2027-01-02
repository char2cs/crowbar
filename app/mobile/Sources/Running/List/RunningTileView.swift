import UIKit

final class RunningTileView: UILabel {
  static let side: CGFloat = 24
  private static let corner: CGFloat = 7
  private static let letters: CGFloat = 14
  private static let glyphs: CGFloat = 18
  private static let fine: CGFloat = 3
  private static let bytes = 4
  private static let deep = 8
  private static let faint: UInt8 = 64

  let picture = UIImageView()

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

  func blank() -> CGFloat {
    layoutIfNeeded()
    let format = UIGraphicsImageRendererFormat()
    format.scale = Self.fine
    let drawn = UIGraphicsImageRenderer(size: bounds.size, format: format)
      .image { layer.render(in: $0.cgContext) }
    return drawn.cgImage.flatMap(Self.firstColumn).map { CGFloat($0) / Self.fine } ?? 0
  }

  private static func firstColumn(of picture: CGImage) -> Int? {
    let (width, height) = (picture.width, picture.height)
    var pixels = [UInt8](repeating: 0, count: width * height * bytes)
    let context = CGContext(
      data: &pixels,
      width: width,
      height: height,
      bitsPerComponent: deep,
      bytesPerRow: width * bytes,
      space: CGColorSpaceCreateDeviceRGB(),
      bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
    )
    context?.draw(picture, in: CGRect(x: 0, y: 0, width: width, height: height))
    return (0..<width).first { isPainted($0, of: pixels, width: width) }
  }

  private static func isPainted(
    _ column: Int,
    of pixels: [UInt8],
    width: Int
  ) -> Bool {
    stride(from: column * bytes + bytes - 1, to: pixels.count, by: width * bytes)
      .contains { pixels[$0] > faint }
  }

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
    case .file(let path):
      picture.image = UIImage(contentsOfFile: path)
    }
  }
}
