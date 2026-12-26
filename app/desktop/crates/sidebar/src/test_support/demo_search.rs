use super::DemoShell;
use crate::session::{ActiveSpace, HostChoice, SearchSource, SearchSpace, SpaceList};

impl SearchSource for DemoShell {
    fn search_spaces(&self) -> Vec<SearchSpace> {
        let Some(shown) = self.shown_host() else {
            return Vec::new();
        };
        let Some(host) = self.hosts().into_iter().find(|host| host.id == shown) else {
            return Vec::new();
        };
        self.projects()
            .into_iter()
            .map(|project| SearchSpace {
                host: host.clone(),
                rows: self.tree(&project.id).rows,
                project,
            })
            .collect()
    }
}
