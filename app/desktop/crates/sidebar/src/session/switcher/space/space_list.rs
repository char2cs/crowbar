pub(in crate::session::switcher) mod scope_sync;

use crate::session::switcher::scope::Project;
use crate::session::switcher::scope::ProjectId;

pub trait SpaceList {
    fn projects(&self) -> Vec<Project>;

    fn projects_among(
        &self,
        leading: usize,
        named: &[ProjectId],
    ) -> Vec<Project> {
        let listed = self.projects().into_iter().enumerate();
        listed
            .filter(|(at, project)| *at < leading || named.contains(&project.id))
            .map(|(_, project)| project)
            .collect()
    }
    fn revision(&self) -> Option<u64> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn a_list_reads_its_leading_spaces_and_the_named_ones_in_order() {
        let data = DemoShell::reference();
        let all = data.projects();
        let far = all.last().expect("a last space").id.clone();
        let some = data.projects_among(1, std::slice::from_ref(&far));
        let ids: Vec<&ProjectId> = some.iter().map(|project| &project.id).collect();
        assert_eq!(ids, [&all[0].id, &far]);
        assert_eq!(data.projects_among(all.len(), &[]), all);
        assert_eq!(data.projects_among(0, &[]), Vec::new());
    }

    #[test]
    fn a_list_that_counts_no_revisions_is_read_every_time() {
        assert_eq!(DemoShell::reference().revision(), None);
    }
}
