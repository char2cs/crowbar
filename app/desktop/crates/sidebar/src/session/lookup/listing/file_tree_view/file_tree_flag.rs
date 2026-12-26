#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub enum FileTreeFlag {
    Hidden,
    Gitignored,
}

impl FileTreeFlag {
    pub const ALL: [Self; 2] = [Self::Hidden, Self::Gitignored];

    pub fn setting_key(self) -> &'static str {
        match self {
            Self::Hidden => "showHiddenFilesInFileTree",
            Self::Gitignored => "showGitignoredFilesInFileTree",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_switch_has_its_own_setting_key() {
        let keys = [FileTreeFlag::Hidden, FileTreeFlag::Gitignored].map(FileTreeFlag::setting_key);
        assert_eq!(
            keys,
            ["showHiddenFilesInFileTree", "showGitignoredFilesInFileTree"]
        );
    }
}
