#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub(crate) enum EntityKind {
    Space,
    Folder,
    Thread,
    Operation,
    Presence,
}

impl EntityKind {
    pub(crate) fn parse(name: &str) -> Option<Self> {
        match name {
            "space" => Some(Self::Space),
            "folder" => Some(Self::Folder),
            "thread" => Some(Self::Thread),
            "operation" => Some(Self::Operation),
            "presence" => Some(Self::Presence),
            _ => None,
        }
    }

    pub(crate) fn name(self) -> &'static str {
        match self {
            Self::Space => "space",
            Self::Folder => "folder",
            Self::Thread => "thread",
            Self::Operation => "operation",
            Self::Presence => "presence",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_kind_parses_from_its_name_and_an_old_one_does_not() {
        let kinds = [
            EntityKind::Space,
            EntityKind::Folder,
            EntityKind::Thread,
            EntityKind::Operation,
            EntityKind::Presence,
        ];
        for kind in kinds {
            assert_eq!(EntityKind::parse(kind.name()), Some(kind));
        }
        assert_eq!(EntityKind::parse("project"), None);
    }
}
