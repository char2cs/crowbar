#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Condition {
    Anywhere,
    Thread,
    Folder,
    OwnThread,
    Unknown,
}

impl Condition {
    pub(crate) fn read(word: &str) -> Self {
        match word {
            "" | "any" | "space" => Self::Anywhere,
            "thread" => Self::Thread,
            "folder" => Self::Folder,
            "own-thread" => Self::OwnThread,
            _ => Self::Unknown,
        }
    }

    pub(crate) fn word(self) -> &'static str {
        match self {
            Self::Anywhere => "any",
            Self::Thread => "thread",
            Self::Folder => "folder",
            Self::OwnThread => "own-thread",
            Self::Unknown => "unknown",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_word_names_one_condition_and_any_other_is_unknown() {
        let cases = [
            ("", Condition::Anywhere),
            ("any", Condition::Anywhere),
            ("space", Condition::Anywhere),
            ("thread", Condition::Thread),
            ("folder", Condition::Folder),
            ("own-thread", Condition::OwnThread),
            ("moon", Condition::Unknown),
        ];
        for (word, expected) in cases {
            assert_eq!(Condition::read(word), expected, "{word:?}");
        }
    }

    #[test]
    fn every_condition_reads_back_from_its_word() {
        for condition in [
            Condition::Anywhere,
            Condition::Thread,
            Condition::Folder,
            Condition::OwnThread,
            Condition::Unknown,
        ] {
            assert_eq!(Condition::read(condition.word()), condition);
        }
    }
}
