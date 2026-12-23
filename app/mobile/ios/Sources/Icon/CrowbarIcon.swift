enum CrowbarIcon: String, CaseIterable {
  case arrowClockwise = "ArrowClockwise"
  case arrowDown = "ArrowDown"
  case arrowElbowDownRight = "ArrowElbowDownRight"
  case atSign = "At"
  case camera = "Camera"
  case caretLeft = "CaretLeft"
  case caretRight = "CaretRight"
  case check = "Check"
  case circle = "Circle"
  case cloud = "Cloud"
  case code = "Code"
  case desktop = "Desktop"
  case downloadSimple = "DownloadSimple"
  case eye = "Eye"
  case file = "File"
  case fileCode = "FileCode"
  case fileImage = "FileImage"
  case fileText = "FileText"
  case folder = "Folder"
  case folderSimple = "FolderSimple"
  case gear = "Gear"
  case gitBranch = "GitBranch"
  case gitPullRequest = "GitPullRequest"
  case globe = "Globe"
  case images = "Images"
  case linkBreak = "LinkBreak"
  case lock = "Lock"
  case lockOpen = "LockOpen"
  case paintBrush = "PaintBrush"
  case paperclip = "Paperclip"
  case palette = "Palette"
  case pencilSimpleLine = "PencilSimpleLine"
  case plus = "Plus"
  case prohibit = "Prohibit"
  case puzzlePiece = "PuzzlePiece"
  case robot = "Robot"
  case terminal = "Terminal"
  case terminalWindow = "TerminalWindow"
  case trash = "Trash"
  case xMark = "X"
  case sidebarToggle = "SidebarToggle"
}

private let phosphorViewBox: Double = 256
private let phosphorStroke: Double = 0
private let chromeViewBox: Double = 24
private let chromeStroke: Double = 2

private func phosphorArt(_ paths: [String]) -> CrowbarIconArt {
  CrowbarIconArt(viewBox: phosphorViewBox, stroke: phosphorStroke, paths: paths)
}

private func chromeArt(_ paths: [String]) -> CrowbarIconArt {
  CrowbarIconArt(viewBox: chromeViewBox, stroke: chromeStroke, paths: paths)
}

extension CrowbarIcon {
  var art: CrowbarIconArt {
    if self == .sidebarToggle { return chromeArt(CrowbarIconPathsThird.sidebarToggle) }
    return phosphorArt([Self.phosphorPaths[self, default: ""]])
  }

  private static let phosphorPaths: [CrowbarIcon: String] = [
    .arrowClockwise: CrowbarIconPathsFirst.arrowClockwise,
    .arrowDown: CrowbarIconPathsFirst.arrowDown,
    .arrowElbowDownRight: CrowbarIconPathsFirst.arrowElbowDownRight,
    .atSign: CrowbarIconPathsFirst.atSign,
    .camera: CrowbarIconPathsFirst.camera,
    .caretLeft: CrowbarIconPathsFirst.caretLeft,
    .caretRight: CrowbarIconPathsFirst.caretRight,
    .check: CrowbarIconPathsFirst.check,
    .circle: CrowbarIconPathsFirst.circle,
    .cloud: CrowbarIconPathsFirst.cloud,
    .code: CrowbarIconPathsFirst.code,
    .desktop: CrowbarIconPathsFirst.desktop,
    .downloadSimple: CrowbarIconPathsFirst.downloadSimple,
    .eye: CrowbarIconPathsFirst.eye,
    .file: CrowbarIconPathsFirst.file,
    .fileCode: CrowbarIconPathsFirst.fileCode,
    .fileImage: CrowbarIconPathsFirst.fileImage,
    .fileText: CrowbarIconPathsFirst.fileText,
    .folder: CrowbarIconPathsFirst.folder,
    .folderSimple: CrowbarIconPathsFirst.folderSimple,
    .gear: CrowbarIconPathsSecond.gear,
    .gitBranch: CrowbarIconPathsSecond.gitBranch,
    .gitPullRequest: CrowbarIconPathsSecond.gitPullRequest,
    .globe: CrowbarIconPathsSecond.globe,
    .images: CrowbarIconPathsSecond.images,
    .linkBreak: CrowbarIconPathsSecond.linkBreak,
    .lock: CrowbarIconPathsSecond.lock,
    .lockOpen: CrowbarIconPathsSecond.lockOpen,
    .paintBrush: CrowbarIconPathsThird.paintBrush,
    .paperclip: CrowbarIconPathsThird.paperclip,
    .palette: CrowbarIconPathsThird.palette,
    .pencilSimpleLine: CrowbarIconPathsThird.pencilSimpleLine,
    .plus: CrowbarIconPathsThird.plus,
    .prohibit: CrowbarIconPathsThird.prohibit,
    .puzzlePiece: CrowbarIconPathsThird.puzzlePiece,
    .robot: CrowbarIconPathsThird.robot,
    .terminal: CrowbarIconPathsThird.terminal,
    .terminalWindow: CrowbarIconPathsThird.terminalWindow,
    .trash: CrowbarIconPathsThird.trash,
    .xMark: CrowbarIconPathsThird.xMark,
  ]
}
