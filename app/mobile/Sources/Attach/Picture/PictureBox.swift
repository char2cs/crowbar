import UIKit
import UniformTypeIdentifiers

struct PictureBox: Sendable {
  let box: PickBox
  let types: Set<String>
  let fit: PictureFit

  func keep(_ file: URL) throws -> PickedFile {
    let type = UTType(filenameExtension: file.pathExtension)
    let bytes = try file.resourceValues(forKeys: [.fileSizeKey]).fileSize ?? 0
    guard let mime = type?.preferredMIMEType,
      types.contains(mime),
      bytes <= fit.maxBytes
    else { return try redraw(file) }
    return try box.keep(file)
  }

  private func redraw(_ file: URL) throws -> PickedFile {
    guard let mime = UTType.jpeg.preferredMIMEType,
      types.contains(mime),
      let image = UIImage(contentsOfFile: file.path)
    else { throw CocoaError(.fileReadCorruptFile) }
    let name = file.deletingPathExtension().appendingPathExtension(for: .jpeg)
    return try box.keep(fit.jpeg(image), as: name.lastPathComponent)
  }
}
