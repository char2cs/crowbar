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

    #[test]
    fn a_directory_reads_the_highest_report_beneath_it_at_any_depth() {
        let statuses = reported(&[
            ("a/b/c.rs", GitStatus::Added),
            ("a/d.rs", GitStatus::Deleted),
            ("a/b/e.rs", GitStatus::Modified),
        ]);
        assert_eq!(statuses.highest_beneath("a"), Some(GitStatus::Deleted));
        assert_eq!(statuses.highest_beneath("a/b"), Some(GitStatus::Modified));
        assert_eq!(statuses.highest_beneath("a/b/c.rs"), None);
        assert_eq!(statuses.highest_beneath("ab"), None);
    }

    #[test]
    fn of_equal_rank_the_last_report_tops_a_directory() {
        let statuses = reported(&[("a/x", GitStatus::Clean), ("a/y", GitStatus::Ignored)]);
        assert_eq!(statuses.highest_beneath("a"), Some(GitStatus::Ignored));
    }

    #[test]
    fn the_first_reported_ancestor_covers_a_path() {
        let statuses = reported(&[
            ("a/b", GitStatus::Added),
            ("a", GitStatus::Untracked),
            ("a/b/c", GitStatus::Deleted),
        ]);
        assert_eq!(statuses.covering("a/b/c/d"), Some(GitStatus::Added));
        assert_eq!(statuses.covering("a/z"), Some(GitStatus::Untracked));
        assert_eq!(statuses.covering("a"), None);
        assert_eq!(statuses.covering("ab/c"), None);
    }

    #[test]
    fn a_path_reported_twice_keeps_its_first_place_and_its_last_status() {
        let statuses = reported(&[
            ("a", GitStatus::Added),
            ("b", GitStatus::Deleted),
            ("a", GitStatus::Modified),
        ]);
        assert_eq!(statuses.get("a"), Some(GitStatus::Modified));
        assert_eq!(statuses.get("b"), Some(GitStatus::Deleted));
        assert_eq!(statuses.get("c"), None);
        assert!(statuses.paths().iter().eq(["a", "b"]));
    }
}
