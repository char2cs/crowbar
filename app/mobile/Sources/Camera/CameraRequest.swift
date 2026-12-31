struct CameraRequest: Decodable, Equatable {
  let frame: Frame
  let target: Frame
  let corner: Double
  let ink: Tint
}
