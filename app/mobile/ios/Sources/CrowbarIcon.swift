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
    switch self {
    case .arrowClockwise:
      phosphorArt([CrowbarIconPathsFirst.arrowClockwise])
    case .arrowDown:
      phosphorArt([CrowbarIconPathsFirst.arrowDown])
    case .arrowElbowDownRight:
      phosphorArt([CrowbarIconPathsFirst.arrowElbowDownRight])
    case .atSign:
      phosphorArt([CrowbarIconPathsFirst.atSign])
    case .camera:
      phosphorArt([CrowbarIconPathsFirst.camera])
    case .caretLeft:
      phosphorArt([CrowbarIconPathsFirst.caretLeft])
    case .caretRight:
      phosphorArt([CrowbarIconPathsFirst.caretRight])
    case .check:
      phosphorArt([CrowbarIconPathsFirst.check])
    case .circle:
      phosphorArt([CrowbarIconPathsFirst.circle])
    case .cloud:
      phosphorArt([CrowbarIconPathsFirst.cloud])
    case .code:
      phosphorArt([CrowbarIconPathsFirst.code])
    case .desktop:
      phosphorArt([CrowbarIconPathsFirst.desktop])
    case .downloadSimple:
      phosphorArt([CrowbarIconPathsFirst.downloadSimple])
    case .eye:
      phosphorArt([CrowbarIconPathsFirst.eye])
    case .file:
      phosphorArt([CrowbarIconPathsFirst.file])
    case .fileCode:
      phosphorArt([CrowbarIconPathsFirst.fileCode])
    case .fileImage:
      phosphorArt([CrowbarIconPathsFirst.fileImage])
    case .fileText:
      phosphorArt([CrowbarIconPathsFirst.fileText])
    case .folder:
      phosphorArt([CrowbarIconPathsFirst.folder])
    case .folderSimple:
      phosphorArt([CrowbarIconPathsFirst.folderSimple])
    case .gear:
      phosphorArt([CrowbarIconPathsSecond.gear])
    case .gitBranch:
      phosphorArt([CrowbarIconPathsSecond.gitBranch])
    case .gitPullRequest:
      phosphorArt([CrowbarIconPathsSecond.gitPullRequest])
    case .globe:
      phosphorArt([CrowbarIconPathsSecond.globe])
    case .images:
      phosphorArt([CrowbarIconPathsSecond.images])
    case .linkBreak:
      phosphorArt([CrowbarIconPathsSecond.linkBreak])
    case .lock:
      phosphorArt([CrowbarIconPathsSecond.lock])
    case .lockOpen:
      phosphorArt([CrowbarIconPathsSecond.lockOpen])
    case .paintBrush:
      phosphorArt([CrowbarIconPathsThird.paintBrush])
    case .paperclip:
      phosphorArt([CrowbarIconPathsThird.paperclip])
    case .palette:
      phosphorArt([CrowbarIconPathsThird.palette])
    case .pencilSimpleLine:
      phosphorArt([CrowbarIconPathsThird.pencilSimpleLine])
    case .plus:
      phosphorArt([CrowbarIconPathsThird.plus])
    case .prohibit:
      phosphorArt([CrowbarIconPathsThird.prohibit])
    case .robot:
      phosphorArt([CrowbarIconPathsThird.robot])
    case .terminal:
      phosphorArt([CrowbarIconPathsThird.terminal])
    case .terminalWindow:
      phosphorArt([CrowbarIconPathsThird.terminalWindow])
    case .trash:
      phosphorArt([CrowbarIconPathsThird.trash])
    case .xMark:
      phosphorArt([CrowbarIconPathsThird.xMark])
    case .sidebarToggle:
      chromeArt(CrowbarIconPathsThird.sidebarToggle)
    }
  }
}
