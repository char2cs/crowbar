struct Variants<Value>: Sendable {
  typealias Read = @Sendable (any Decoder) throws -> Value

  private enum Key: String, CodingKey {
    case kind
  }

  private let reads: [String: Read]

  var kinds: Set<String> { Set(reads.keys) }

  init(_ reads: [String: Read]) {
    self.reads = reads
  }

  func read(_ decoder: any Decoder) throws -> Value {
    let fields = try decoder.container(keyedBy: Key.self)
    let kind = try fields.decode(String.self, forKey: .kind)
    guard let read = reads[kind] else {
      throw DecodingError.dataCorruptedError(
        forKey: .kind,
        in: fields,
        debugDescription: "Nobody draws \(kind)"
      )
    }
    return try read(decoder)
  }

  static func each<Part: Decodable & Sendable>(
    _: Part.Type,
    _ wrap: @escaping @Sendable (Part) -> Value
  ) -> Read {
    { try wrap(Part(from: $0)) }
  }

  static func only(_ value: @escaping @Sendable () -> Value) -> Read {
    { _ in value() }
  }
}
