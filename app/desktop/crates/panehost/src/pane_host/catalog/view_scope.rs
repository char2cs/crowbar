#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ViewScope {
    Folder,
    Thread,
}

impl ViewScope {
    #[must_use]
    pub fn parse(declared: &str) -> Option<Self> {
        match declared {
            "folder" => Some(Self::Folder),
            "thread" => Some(Self::Thread),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_view_applies_to_a_folder_or_a_thread_and_nothing_else() {
        let cases = [
            ("folder", Some(ViewScope::Folder)),
            ("thread", Some(ViewScope::Thread)),
            ("any", None),
            ("", None),
        ];
        for (declared, scope) in cases {
            assert_eq!(ViewScope::parse(declared), scope, "{declared:?}");
        }
    }
}
