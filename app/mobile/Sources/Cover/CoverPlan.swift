struct CoverPlan {
  enum Step: Equatable {
    case rest
    case present(Int)
    case dismiss(Int)
  }

  private var wanted: [Int] = []
  private var shown: [Int] = []
  private var moving = false
  private var count = 0

  mutating func add() -> Int {
    count += 1
    wanted.append(count)
    return count
  }

  mutating func remove(_ cover: Int) {
    wanted.removeAll { $0 == cover }
  }

  mutating func left(_ cover: Int) {
    remove(cover)
    guard let place = shown.firstIndex(of: cover) else { return }
    shown.removeSubrange(place...)
  }

  mutating func hold() {
    moving = true
  }

  mutating func settle() {
    moving = false
  }

  mutating func next() -> Step {
    guard !moving, wanted != shown else { return .rest }
    moving = true
    let kept = zip(wanted, shown).prefix { $0 == $1 }.count
    guard kept == shown.count else {
      let cover = shown[kept]
      shown.removeSubrange(kept...)
      return .dismiss(cover)
    }
    let cover = wanted[kept]
    shown.append(cover)
    return .present(cover)
  }

  func wants(_ cover: Int) -> Bool { wanted.contains(cover) }

  func knows(_ cover: Int) -> Bool { wants(cover) || shown.contains(cover) }
}
