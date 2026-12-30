import UIKit

struct PictureFit: Sendable {
  private static let largestStep = 0.9

  let maxBytes: Int

  func jpeg(_ image: UIImage) throws -> Data {
    var data = try PickBox.jpeg(image)
    var scale = 1.0
    while data.count > maxBytes {
      let wanted = (Double(maxBytes) / Double(data.count)).squareRoot()
      scale *= min(wanted, Self.largestStep)
      data = try PickBox.jpeg(draw(image, at: scale))
    }
    return data
  }

  private func draw(
    _ image: UIImage,
    at scale: Double
  ) throws -> UIImage {
    let size = CGSize(
      width: (image.size.width * scale).rounded(.down),
      height: (image.size.height * scale).rounded(.down)
    )
    guard min(size.width, size.height) >= 1 else { throw CocoaError(.fileWriteOutOfSpace) }
    let format = UIGraphicsImageRendererFormat()
    format.scale = 1
    format.opaque = true
    let place = CGRect(origin: .zero, size: size)
    return UIGraphicsImageRenderer(size: size, format: format)
      .image { paper in
        UIColor.white.setFill()
        paper.fill(place)
        image.draw(in: place)
      }
  }
}
