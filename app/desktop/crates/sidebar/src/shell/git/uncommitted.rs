use std::sync::Arc;

use indexmap::IndexSet;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Uncommitted {
    paths: Arc<IndexSet<String>>,
}

impl Uncommitted {
    #[must_use]
    pub fn len(&self) -> usize {
        self.paths.len()
    }

    #[must_use]
    pub fn is_empty(&self) -> bool {
        self.paths.is_empty()
    }

    #[must_use]
    pub fn get(
        &self,
        index: usize,
    ) -> Option<&str> {
        self.paths.get_index(index).map(String::as_str)
    }

    #[must_use]
    pub fn contains(
        &self,
        path: &str,
    ) -> bool {
        self.paths.contains(path)
    }

    pub fn iter(&self) -> impl Iterator<Item = &str> {
        self.paths.iter().map(String::as_str)
    }
}

impl From<Arc<IndexSet<String>>> for Uncommitted {
    fn from(paths: Arc<IndexSet<String>>) -> Self {
        Self { paths }
    }
}

impl FromIterator<String> for Uncommitted {
    fn from_iter<Paths: IntoIterator<Item = String>>(paths: Paths) -> Self {
        Self {
            paths: Arc::new(paths.into_iter().collect()),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn listed(paths: &[&str]) -> Uncommitted {
        paths.iter().map(|path| (*path).to_owned()).collect()
    }

    #[test]
    fn the_paths_keep_the_order_they_were_listed_in() {
        let list = listed(&["b.rs", "a.rs", "c/d.rs"]);
        assert_eq!(list.len(), 3);
        assert_eq!(list.iter().collect::<Vec<_>>(), ["b.rs", "a.rs", "c/d.rs"]);
        assert_eq!(list.get(1), Some("a.rs"));
        assert_eq!(list.get(3), None);
    }

    #[test]
    fn a_path_is_found_without_walking_the_list() {
        let cases = [
            (&["a.rs", "b.rs"][..], "b.rs", true, false),
            (&["a.rs", "b.rs"][..], "c.rs", false, false),
            (&[][..], "a.rs", false, true),
        ];
        for (paths, probe, found, empty) in cases {
            let list = listed(paths);
            assert_eq!(list.contains(probe), found, "{probe} in {paths:?}");
            assert_eq!(list.is_empty(), empty, "{paths:?}");
        }
    }

    #[test]
    fn a_clone_shares_the_one_list() {
        let list = listed(&["a.rs"]);
        let copy = list.clone();
        let (held, shared) = (list.get(0), copy.get(0));
        assert!(std::ptr::eq(held.unwrap(), shared.unwrap()));
    }
}
