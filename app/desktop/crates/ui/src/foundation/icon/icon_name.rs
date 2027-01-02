macro_rules! icon_names {
    ($($stem:literal { $($variant:ident: $weight:ident),+ }),* $(,)?) => {
        #[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
        #[non_exhaustive]
        pub enum IconName {
            $($(
                #[doc = concat!("Phosphor `", $stem, "`, ", stringify!($weight), ".")]
                $variant,
            )+)*
        }

        impl IconName {
            pub const ALL: &'static [IconName] = &[$($(IconName::$variant,)+)*];

            pub fn path(self) -> &'static str {
                match self {
                    $($(IconName::$variant => {
                        concat!("icons/", stringify!($weight), "/", $stem, ".svg")
                    })+)*
                }
            }

            pub(crate) fn bytes(self) -> &'static [u8] {
                match self {
                    $($(IconName::$variant => include_bytes!(concat!(
                        "../../../assets/icons/",
                        stringify!($weight),
                        "/",
                        $stem,
                        ".svg"
                    )),)+)*
                }
            }
        }
    };
}

const FILE_TYPE: &str = ".svg";
const JOINT: char = '-';
const PLAIN: &str = "regular";
const WEIGHTS: [&str; 3] = ["fill", "bold", "duotone"];

impl IconName {
    #[must_use]
    pub fn symbol(self) -> String {
        let file = self.path().trim_end_matches(FILE_TYPE);
        let mut parts = file.rsplit('/');
        let (stem, weight) = (parts.next(), parts.next());
        let weight = weight.filter(|weight| *weight != PLAIN);
        let words = stem.into_iter().chain(weight);
        words
            .flat_map(|word| word.split(JOINT))
            .map(capital)
            .collect()
    }

    pub fn named(name: &str) -> Option<Self> {
        let weighted = WEIGHTS.iter().find_map(|weight| {
            let stem = name.strip_suffix(weight)?.strip_suffix('-')?;
            Self::in_weight(weight, stem)
        });
        weighted
            .or_else(|| Self::in_weight(PLAIN, name))
            .or_else(|| {
                WEIGHTS
                    .iter()
                    .find_map(|weight| Self::in_weight(weight, name))
            })
    }

    pub fn in_weight(
        weight: &str,
        stem: &str,
    ) -> Option<Self> {
        let file = format!("/{weight}/{stem}{FILE_TYPE}");
        Self::ALL
            .iter()
            .copied()
            .find(|icon| icon.path().ends_with(&file))
    }
}

impl From<IconName> for String {
    fn from(icon: IconName) -> Self {
        icon.symbol()
    }
}

impl From<IconName> for &'static [u8] {
    fn from(icon: IconName) -> Self {
        icon.bytes()
    }
}

fn capital(word: &str) -> String {
    let mut letters = word.chars();
    let first = letters.next().map(|letter| letter.to_ascii_uppercase());
    first.into_iter().chain(letters).collect()
}

icon_names! {
    "chats-circle" { ChatsCircle: regular, ChatsCircleFill: fill },
    "folder-open" { FolderOpen: regular, FolderOpenFill: fill, FolderOpenDuotone: duotone },
    "folder" { Folder: regular, FolderFill: fill, FolderDuotone: duotone },
    "git-branch" { GitFork: regular, GitForkBold: bold, GitForkFill: fill, GitForkDuotone: duotone },
    "gear" { Gear: regular, GearDuotone: duotone },
    "plus" { Plus: regular, PlusBold: bold },
    "books" { Books: regular, BooksDuotone: duotone },
    "lock" { Lock: regular, LockFill: fill },
    "lock-open" { LockOpen: regular },
    "git-merge" { GitMerge: regular },
    "git-diff" { GitDiff: regular, GitDiffFill: fill },
    "git-pull-request" { GitMergeRequest: regular, GitMergeRequestDuotone: duotone },
    "warning" { Warning: regular },
    "arrow-clockwise" { ArrowClockwise: regular, ArrowClockwiseBold: bold },
    "arrow-elbow-down-right" { ArrowElbowDownRight: regular, ArrowElbowDownRightBold: bold },
    "dots-three" { DotsThree: regular, DotsThreeBold: bold },
    "link-break" { LinkBreak: regular, LinkBreakBold: bold },
    "x" { X: regular, XBold: bold },
    "caret-right" { CaretRight: regular, CaretRightBold: bold },
    "caret-left" { CaretLeft: regular },
    "caret-down" { CaretDown: regular, CaretDownBold: bold },
    "caret-up" { CaretUp: regular, CaretUpBold: bold },
    "caret-up-down" { CaretUpDown: regular, CaretUpDownBold: bold },
    "check" { Check: regular, CheckBold: bold },
    "push-pin" { PushPin: regular, PushPinFill: fill },
    "warning-circle" { WarningCircle: regular, WarningCircleFill: fill },
    "check-circle" { CheckCircle: regular, CheckCircleFill: fill },
    "info" { Info: regular, InfoFill: fill },
    "circle-notch" { CircleNotch: regular, CircleNotchBold: bold },
    "code" { Code: regular },
    "square-split-horizontal" { SquareSplitHorizontal: regular },
    "copy" { Copy: regular },
    "arrow-counter-clockwise" { ArrowCounterClockwise: regular },
    "arrow-u-up-left" { ArrowUUpLeft: regular, ArrowUUpLeftBold: bold },
    "terminal-window" { TerminalWindow: regular, TerminalWindowDuotone: duotone },
    "terminal" { Terminal: regular },
    "globe" { Globe: regular, GlobeDuotone: duotone },
    "trash" { Trash: regular },
    "magnifying-glass" { MagnifyingGlass: regular },
    "text-aa" { TextAa: regular },
    "text-t" { TextT: regular },
    "brackets-curly" { BracketsCurly: regular },
    "skull" { Skull: regular },
    "robot" { Robot: regular, RobotDuotone: duotone },
    "pulse" { PulseDuotone: duotone },
    "keyboard" { Keyboard: regular, KeyboardDuotone: duotone },
    "hard-drives" { HardDrives: regular, HardDrivesDuotone: duotone },
    "device-mobile" { DeviceMobile: regular, DeviceMobileDuotone: duotone },
    "paint-brush" { PaintBrush: regular, PaintBrushDuotone: duotone },
    "code-block" { CodeBlockDuotone: duotone },
    "tree-structure" { TreeStructureDuotone: duotone },
    "dots-six-vertical" { DotsSixVertical: regular, DotsSixVerticalBold: bold },
    "arrows-out-simple" { ArrowsOutSimple: regular, ArrowsOutSimpleBold: bold },
    "file-plus" { FilePlus: regular },
    "folder-plus" { FolderPlus: regular },
    "caret-double-up" { CaretDoubleUp: regular },
    "image" { Image: regular },
    "link" { Link: regular },
    "file-text" { FileText: regular },
    "file" { File: regular },
    "folder-simple-plus" { FolderSimplePlus: regular },
    "folder-minus" { FolderMinus: regular },
    "scissors" { Scissors: regular },
    "copy-simple" { CopySimple: regular },
    "cloud" { Cloud: regular, CloudFill: fill },
    "desktop" { Desktop: regular, DesktopFill: fill },
    "pencil" { Pencil: regular },
    "upload" { Upload: regular },
    "smiley" { Smiley: regular },
    "star" { Star: regular },
    "minus" { Minus: regular },
    "x-circle" { XCircle: regular },
    "crosshair" { Crosshair: regular },
    "arrow-right" { ArrowRight: regular },
    "arrow-left" { ArrowLeft: regular },
    "arrow-up" { ArrowUp: regular },
    "arrow-down" { ArrowDown: regular },
    "text-align-justify" { TextAlignJustify: regular },
    "swap" { Swap: regular },
    "checks" { Checks: regular },
    "funnel" { Funnel: regular },
    "eye" { Eye: regular },
    "upload-simple" { UploadSimple: regular },
    "download-simple" { DownloadSimple: regular, DownloadSimpleBold: bold },
    "pencil-simple" { PencilSimple: regular },
    "floppy-disk" { FloppyDisk: regular },
    "sidebar-toggle" { SidebarToggle: regular },
    "sidebar-toggle-right" { SidebarToggleRight: regular },
    "sun" { Sun: regular },
    "moon" { MoonFill: fill },
    "circle-half" { CircleHalfFill: fill },
    "share-network" { ShareNetwork: regular },
    "at" { At: regular },
    "camera" { Camera: regular },
    "circle" { CircleFill: fill },
    "clock" { Clock: regular },
    "file-code" { FileCode: regular },
    "file-image" { FileImage: regular },
    "folder-simple" { FolderSimple: regular },
    "images" { Images: regular },
    "paperclip" { Paperclip: regular },
    "palette" { Palette: regular },
    "pencil-simple-line" { PencilSimpleLine: regular },
    "prohibit" { Prohibit: regular },
    "puzzle-piece" { PuzzlePiece: regular },
    "shield-check" { ShieldCheck: regular },
}

#[cfg(test)]
mod tests {
    use std::collections::HashSet;

    use super::*;

    #[test]
    fn paths_are_unique_kebab_case_files_in_a_weight_folder() {
        let paths: HashSet<_> = IconName::ALL.iter().map(|name| name.path()).collect();
        assert_eq!(paths.len(), IconName::ALL.len());
        assert!(paths.iter().all(|path| {
            path.chars()
                .all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || "-/.".contains(c))
        }));
    }

    #[test]
    fn a_name_an_extension_gives_finds_its_icon_and_weight() {
        const CASES: &[(&str, Option<IconName>)] = &[
            ("lock", Some(IconName::Lock)),
            ("lock-fill", Some(IconName::LockFill)),
            ("moon", Some(IconName::MoonFill)),
            ("git-diff", Some(IconName::GitDiff)),
            ("download-simple-bold", Some(IconName::DownloadSimpleBold)),
            ("trash-fill", None),
            ("regular/lock", None),
            ("", None),
        ];
        for &(name, found) in CASES {
            assert_eq!(IconName::named(name), found, "{name}");
        }
    }

    fn place(symbol: &str) -> String {
        let letters = symbol.chars().flat_map(|letter| {
            let joint = letter.is_ascii_uppercase().then_some(JOINT);
            joint.into_iter().chain([letter.to_ascii_lowercase()])
        });
        letters.skip(1).collect()
    }

    #[test]
    fn a_symbol_leads_the_phone_to_the_same_file() {
        const CASES: &[(IconName, &str)] = &[
            (IconName::Check, "Check"),
            (IconName::X, "X"),
            (IconName::ArrowUUpLeft, "ArrowUUpLeft"),
            (IconName::GitForkFill, "GitBranchFill"),
        ];
        for &(name, symbol) in CASES {
            assert_eq!(name.symbol(), symbol, "{name:?}");
        }
        for &name in IconName::ALL {
            assert_eq!(IconName::named(&place(&name.symbol())), Some(name));
        }
    }

    #[test]
    fn each_variant_names_its_own_weight() {
        const CASES: &[(IconName, &str)] = &[
            (IconName::Gear, "icons/regular/gear.svg"),
            (IconName::GearDuotone, "icons/duotone/gear.svg"),
            (IconName::GitForkFill, "icons/fill/git-branch.svg"),
            (IconName::ArrowUUpLeftBold, "icons/bold/arrow-u-up-left.svg"),
        ];
        for &(name, path) in CASES {
            assert_eq!(name.path(), path, "{name:?}");
            assert!(name.bytes().starts_with(b"<svg"), "{name:?}");
        }
    }
}
