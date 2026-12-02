use std::collections::HashMap;
use std::sync::Arc;

use indexmap::{IndexMap, IndexSet};

use sidebar::GitStatus;

use crate::live::held::panel_state::ignore_rules::ancestors;

#[derive(Debug, Clone, Default)]
pub(crate) struct Statuses {
    paths: Arc<IndexSet<String>>,
    marks: Vec<GitStatus>,
    beneath: HashMap<String, GitStatus>,
}

fn raise(
    beneath: &mut HashMap<String, GitStatus>,
    parent: &str,
    status: GitStatus,
) {
    let Some(held) = beneath.get_mut(parent) else {
        beneath.insert(parent.to_owned(), status);
        return;
    };
    if status.priority() >= held.priority() {
        *held = status;
    }
}

impl FromIterator<(String, GitStatus)> for Statuses {
    fn from_iter<Reports: IntoIterator<Item = (String, GitStatus)>>(reports: Reports) -> Self {
        let reported: IndexMap<String, GitStatus> = reports.into_iter().collect();
        let (paths, marks): (IndexSet<String>, Vec<GitStatus>) = reported.into_iter().unzip();
        let mut beneath = HashMap::new();
        let parents = paths.iter().zip(&marks).flat_map(|(path, status)| {
            ancestors(path)
                .filter(|parent| !parent.is_empty())
                .map(move |parent| (parent, *status))
        });
        for (parent, status) in parents {
            raise(&mut beneath, parent, status);
        }
        Self {
            paths: Arc::new(paths),
            marks,
            beneath,
        }
    }
}

impl Statuses {
    pub(crate) fn get(
        &self,
        path: &str,
    ) -> Option<GitStatus> {
        let at = self.paths.get_index_of(path)?;
        self.marks.get(at).copied()
    }

    pub(crate) fn highest_beneath(
        &self,
        directory: &str,
    ) -> Option<GitStatus> {
        self.beneath.get(directory).copied()
    }

    pub(crate) fn covering(
        &self,
        path: &str,
    ) -> Option<GitStatus> {
        ancestors(path)
            .filter(|parent| !parent.is_empty())
            .filter_map(|parent| self.paths.get_index_of(parent))
            .min()
            .and_then(|order| self.marks.get(order).copied())
    }

    pub(crate) fn paths(&self) -> &Arc<IndexSet<String>> {
        &self.paths
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn reported(reports: &[(&str, GitStatus)]) -> Statuses {
        reports
            .iter()
            .map(|(path, status)| ((*path).to_owned(), *status))
            .collect()
    }

    enum Read {
        Beneath(&'static str),
        Covering(&'static str),
        Get(&'static str),
    }

    type Reports = &'static [(&'static str, GitStatus)];
    type Case = (&'static str, Reports, Read, Option<GitStatus>);

    const TABLE: &[Case] = &[
        (
            "a directory reads the highest report beneath it at any depth",
            &[
                ("a/b/c.rs", GitStatus::Added),
                ("a/d.rs", GitStatus::Deleted),
                ("a/b/e.rs", GitStatus::Modified),
            ],
            Read::Beneath("a"),
            Some(GitStatus::Deleted),
        ),
        (
            "a nested directory reads only its own subtree",
            &[
                ("a/b/c.rs", GitStatus::Added),
                ("a/d.rs", GitStatus::Deleted),
                ("a/b/e.rs", GitStatus::Modified),
            ],
            Read::Beneath("a/b"),
            Some(GitStatus::Modified),
        ),
        (
            "a file has nothing beneath it",
            &[("a/b/c.rs", GitStatus::Added)],
            Read::Beneath("a/b/c.rs"),
            None,
        ),
        (
            "a sibling sharing a name prefix is not beneath",
            &[("a/b/c.rs", GitStatus::Added)],
            Read::Beneath("ab"),
            None,
        ),
        (
            "of equal rank the last report tops a directory",
            &[("a/x", GitStatus::Clean), ("a/y", GitStatus::Ignored)],
            Read::Beneath("a"),
            Some(GitStatus::Ignored),
        ),
        (
            "the first reported ancestor covers a deep path",
            &[
                ("a/b", GitStatus::Added),
                ("a", GitStatus::Untracked),
                ("a/b/c", GitStatus::Deleted),
            ],
            Read::Covering("a/b/c/d"),
            Some(GitStatus::Added),
        ),
        (
            "a shallower ancestor covers a sibling path",
            &[
                ("a/b", GitStatus::Added),
                ("a", GitStatus::Untracked),
                ("a/b/c", GitStatus::Deleted),
            ],
            Read::Covering("a/z"),
            Some(GitStatus::Untracked),
        ),
        (
            "a reported path is not its own cover",
            &[("a", GitStatus::Untracked)],
            Read::Covering("a"),
            None,
        ),
        (
            "a name prefix is not an ancestor",
            &[("a", GitStatus::Untracked)],
            Read::Covering("ab/c"),
            None,
        ),
        (
            "a path reported twice keeps its last status",
            &[
                ("a", GitStatus::Added),
                ("b", GitStatus::Deleted),
                ("a", GitStatus::Modified),
            ],
            Read::Get("a"),
            Some(GitStatus::Modified),
        ),
        (
            "a path reported once keeps its status",
            &[("a", GitStatus::Added), ("b", GitStatus::Deleted)],
            Read::Get("b"),
            Some(GitStatus::Deleted),
        ),
        (
            "an unreported path has no status",
            &[("a", GitStatus::Added)],
            Read::Get("c"),
            None,
        ),
    ];

    #[test]
    fn statuses_read_as_reported() {
        for (name, reports, read, expected) in TABLE {
            let statuses = reported(reports);
            let actual = match read {
                Read::Beneath(path) => statuses.highest_beneath(path),
                Read::Covering(path) => statuses.covering(path),
                Read::Get(path) => statuses.get(path),
            };
            assert_eq!(actual, *expected, "{name}");
        }
    }

    #[test]
    fn a_path_reported_twice_keeps_its_first_place() {
        let statuses = reported(&[
            ("a", GitStatus::Added),
            ("b", GitStatus::Deleted),
            ("a", GitStatus::Modified),
        ]);
        assert!(statuses.paths().iter().eq(["a", "b"]));
    }
}
