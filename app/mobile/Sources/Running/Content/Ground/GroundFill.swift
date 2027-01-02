enum GroundFill: Decodable, Equatable {
  case solid(Tint)
  case wash(String)

  private struct Solid: Decodable {
    let color: Tint
  }

  private struct Wash: Decodable {
    let png: String
  }

  static let variants = Variants<Self>([
    "solid": Variants.each(Solid.self) { .solid($0.color) },
    "wash": Variants.each(Wash.self) { .wash($0.png) },
  ])

  init(from decoder: any Decoder) throws {
    self = try Self.variants.read(decoder)
  }
}
