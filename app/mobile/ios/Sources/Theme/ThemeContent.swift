struct ThemeContent: Decodable, Equatable {
  let title: String
  let dots: [ThemeDot]
  let strength: ThemeAmount
  let textures: [Choice]
  let texture: String?
  let depth: ThemeAmount
  let scheme: Scheme
  let swatches: [Tint]
  let steps: [ThemeStep]

  var textureTitle: String { textures.first { $0.id == texture }?.title ?? "" }

  var nextTexture: String? {
    guard !textures.isEmpty else { return nil }
    let place = textures.firstIndex { $0.id == texture } ?? textures.count - 1
    return textures[(place + 1) % textures.count].id
  }
}
