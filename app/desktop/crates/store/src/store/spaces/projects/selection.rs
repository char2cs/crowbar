use crate::store::Store;

impl Store {
    pub fn active_project(&self) -> Option<String> {
        self.hub.read(|state| {
            crate::model::sidebar::reads::active_project(state).map(|id| id.as_str().to_owned())
        })
    }

    pub fn chosen_project(&self) -> Option<String> {
        self.hub.read(|state| {
            crate::model::sidebar::reads::chosen_project(state).map(|id| id.as_str().to_owned())
        })
    }

    pub fn visited_project(&self) -> Option<String> {
        self.hub.read(|state| {
            crate::model::sidebar::reads::visited(state).map(|id| id.as_str().to_owned())
        })
    }

    pub fn visit(
        &self,
        project: Option<&str>,
    ) {
        if self.hub.read(|state| state.visiting.as_deref() == project) {
            return;
        }
        self.hub
            .edit_view(|state| state.visiting = project.map(str::to_owned));
    }
}

#[cfg(test)]
mod tests {
    use sidebar::SpaceList as _;

    use crate::test_support::local_store;

    #[tokio::test]
    async fn visiting_reads_no_tree_again_and_an_unlisted_space_is_not_shown() {
        let data = local_store(1);
        let listed = data.view(crate::model::live::Follower::MAIN).revision();
        data.visit(Some("gone"));
        data.follow(crate::model::live::Follower::MAIN, Some("t"));
        assert_eq!(
            data.view(crate::model::live::Follower::MAIN).revision(),
            listed,
            "no tree to read again"
        );
        assert_eq!(data.visited_project(), None);
        assert_eq!(data.active_project(), data.chosen_project());
    }
}
