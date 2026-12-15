#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RemovalKind {
    Project,
    Chat,
    Folder,
}

impl RemovalKind {
    pub(crate) fn noun(self) -> &'static str {
        match self {
            Self::Project => "space",
            Self::Chat => "chat",
            Self::Folder => "folder",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_kind_is_named_by_its_noun() {
        let cases = [
            (RemovalKind::Project, "space"),
            (RemovalKind::Chat, "chat"),
            (RemovalKind::Folder, "folder"),
        ];
        for (kind, noun) in cases {
            assert_eq!(kind.noun(), noun, "{kind:?} noun");
        }
    }
}
