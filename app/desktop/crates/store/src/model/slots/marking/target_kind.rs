#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum TargetKind {
    Folder,
    Thread,
    Space,
    File,
    Panel,
}

impl TargetKind {
    pub fn parse(text: &str) -> Option<Self> {
        match text {
            "folder" => Some(Self::Folder),
            "thread" => Some(Self::Thread),
            "space" => Some(Self::Space),
            "file" => Some(Self::File),
            "panel" => Some(Self::Panel),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_known_target_kind_parses_and_an_unknown_one_does_not() {
        let cases = [
            ("folder", Some(TargetKind::Folder)),
            ("thread", Some(TargetKind::Thread)),
            ("space", Some(TargetKind::Space)),
            ("file", Some(TargetKind::File)),
            ("panel", Some(TargetKind::Panel)),
            ("terminal", None),
            ("", None),
        ];
        for (text, expected) in cases {
            assert_eq!(TargetKind::parse(text), expected, "{text}");
        }
    }
}
