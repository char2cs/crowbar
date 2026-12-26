use crate::model::live::FolderRecord;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Level {
    Top,
    Nested,
}

impl Level {
    pub(crate) fn under(
        folder: &FolderRecord,
        parent: Option<&FolderRecord>,
    ) -> Self {
        if parent.is_some_and(|parent| parent.owner == folder.owner) {
            return Self::Nested;
        }
        Self::Top
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn owned_by(owner: &str) -> FolderRecord {
        FolderRecord {
            owner: owner.into(),
            ..FolderRecord::default()
        }
    }

    #[test]
    fn a_folder_is_nested_only_under_a_parent_of_its_own_owner() {
        let git = owned_by("git");
        let cases = [
            (Some(owned_by("git")), Level::Nested),
            (Some(owned_by("user")), Level::Top),
            (None, Level::Top),
        ];
        for (parent, expected) in cases {
            assert_eq!(Level::under(&git, parent.as_ref()), expected);
        }
    }
}
