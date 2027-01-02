struct RunningText: Decodable, Equatable {
  static let usual = RunningText(
    scale: 1,
    huge: false,
    name: 17,
    monoName: 15.5,
    nameLine: 22,
    detail: 13.5,
    monoDetail: 12,
    detailLine: 18,
    spinner: 17,
    gap: 12,
    partsGap: 5
  )

  let scale: Double
  let huge: Bool
  let name: Double
  let monoName: Double
  let nameLine: Double
  let detail: Double
  let monoDetail: Double
  let detailLine: Double
  let spinner: Double
  let gap: Double
  let partsGap: Double
}
