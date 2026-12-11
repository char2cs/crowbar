#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum GitStatus {
    #[default]
    Clean,
    Added,
    Modified,
    StagedModified,
    Renamed,
    Deleted,
    Untracked,
    Ignored,
}

impl GitStatus {
    pub fn letter(self) -> Option<char> {
        match self {
            Self::Clean | Self::Ignored => None,
            Self::Added => Some('A'),
            Self::Modified | Self::StagedModified => Some('M'),
            Self::Renamed => Some('R'),
            Self::Deleted => Some('D'),
            Self::Untracked => Some('U'),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn letters_follow_the_status() {
        let cases = [
            (GitStatus::Clean, None),
            (GitStatus::Ignored, None),
            (GitStatus::Added, Some('A')),
            (GitStatus::Modified, Some('M')),
            (GitStatus::Deleted, Some('D')),
            (GitStatus::Untracked, Some('U')),
            (GitStatus::Renamed, Some('R')),
            (GitStatus::StagedModified, Some('M')),
        ];
        for (status, letter) in cases {
            assert_eq!(status.letter(), letter, "{status:?}");
        }
    }
}
