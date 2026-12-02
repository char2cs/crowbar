use std::collections::BTreeSet;

pub(super) struct ChangeKey {
    pub(super) stamp: u64,
    pub(super) revision: u64,
    pub(super) folds: BTreeSet<String>,
}

impl ChangeKey {
    pub(super) fn is_for(
        &self,
        (stamp, revision): (u64, u64),
        folds: &BTreeSet<String>,
    ) -> bool {
        (self.stamp, self.revision) == (stamp, revision) && &self.folds == folds
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use super::ChangeKey;

    fn folds(paths: &[&str]) -> BTreeSet<String> {
        paths.iter().map(|path| (*path).to_owned()).collect()
    }

    #[test]
    fn a_key_matches_only_the_versions_and_folds_it_was_built_for() {
        let key = ChangeKey {
            stamp: 3,
            revision: 5,
            folds: folds(&["src"]),
        };
        let cases = [
            ((3, 5), folds(&["src"]), true),
            ((4, 5), folds(&["src"]), false),
            ((3, 6), folds(&["src"]), false),
            ((3, 5), folds(&[]), false),
            ((3, 5), folds(&["src", "docs"]), false),
        ];
        for (versions, folded, expected) in cases {
            assert_eq!(
                key.is_for(versions, &folded),
                expected,
                "{versions:?} {folded:?}"
            );
        }
    }
}
