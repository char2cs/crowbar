enum AddFileState: Decodable, Equatable {
  case uploading(percent: Double)
  case waiting
  case done
  case failed(retry: Bool)

  private struct Uploading: Decodable {
    let percent: Double
  }

  private struct Failed: Decodable {
    let retry: Bool
  }

  static let variants = Variants<Self>([
    "uploading": Variants.each(Uploading.self) { .uploading(percent: $0.percent) },
    "waiting": Variants.only { .waiting },
    "done": Variants.only { .done },
    "failed": Variants.each(Failed.self) { .failed(retry: $0.retry) },
  ])

  var mark: Symbol? {
    guard self == .waiting else { return nil }
    return .own(.clock)
  }

  init(from decoder: any Decoder) throws {
    self = try Self.variants.read(decoder)
  }
}
