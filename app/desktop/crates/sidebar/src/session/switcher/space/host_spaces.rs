use crate::session::HostId;
use crate::session::switcher::ScopeSync;
use crate::session::switcher::scope::Project;

pub trait HostSpaces {
    fn sync_on(
        &self,
        host: &HostId,
    ) -> ScopeSync;
    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project>;
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn a_host_lists_only_its_own_spaces() {
        let shell = DemoShell::rich();
        let listed = |host: &str| shell.projects_on(&HostId::from(host)).len();
        assert_eq!((listed("local"), listed("devbox")), (3, 0));
    }
}
