pub(super) mod scope_sync;

use crate::shell::switcher::project::Project;
use crate::shell::switcher::space_list::scope_sync::ScopeSync;

pub trait SpaceList {
    fn sync(&self) -> ScopeSync;
    fn projects(&self) -> Vec<Project>;
    fn revision(&self) -> Option<u64> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn a_list_that_counts_no_revisions_is_read_every_time() {
        assert_eq!(DemoShell::reference().revision(), None);
    }
}
