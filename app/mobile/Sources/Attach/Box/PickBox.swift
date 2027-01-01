import OSLog
import UIKit
import UniformTypeIdentifiers

struct PickBox: Sendable {
  private static let anything = "application/octet-stream"
  private static let quality: CGFloat = 0.9

  let folder: URL

  func keep(_ file: URL) throws -> PickedFile {
    let kept = try place(for: file.lastPathComponent)
    try FileManager.default.copyItem(at: file, to: kept)
    return try picked(kept)
  }

  func keep(
    _ data: Data,
    as name: String
  ) throws -> PickedFile {
    let kept = try place(for: name)
    try data.write(to: kept)
    return try picked(kept)
  }

  func keep(
    _ image: UIImage,
    as name: String
  ) throws -> PickedFile {
    try keep(Self.jpeg(image), as: name)
  }

  func drop(_ paths: [String]) {
    let kept = folder.standardizedFileURL
    let own = paths.map { URL(fileURLWithPath: $0).standardizedFileURL.deletingLastPathComponent() }
    for place in own where place.deletingLastPathComponent().path == kept.path { delete(place) }
  }

  func clear() {
    if FileManager.default.fileExists(atPath: folder.path) { delete(folder) }
  }

  static func jpeg(_ image: UIImage) throws -> Data {
    guard let data = image.jpegData(compressionQuality: quality) else {
      throw CocoaError(.fileWriteUnknown)
    }
    return data
  }

  private func delete(_ place: URL) {
    do {
      try FileManager.default.removeItem(at: place)
    } catch {
      Logger().error("Picked files could not be deleted: \(error)")
    }
  }

  private func place(for name: String) throws -> URL {
    let own = folder.appendingPathComponent(UUID().uuidString, isDirectory: true)
    try FileManager.default.createDirectory(at: own, withIntermediateDirectories: true)
    return own.appendingPathComponent(name)
  }

  private func picked(_ file: URL) throws -> PickedFile {
    let values = try file.resourceValues(forKeys: [.fileSizeKey])
    let type = UTType(filenameExtension: file.pathExtension)
    return PickedFile(
      name: file.lastPathComponent,
      path: file.path,
      mime: type?.preferredMIMEType ?? Self.anything,
      bytes: values.fileSize ?? 0
    )
  }
}
