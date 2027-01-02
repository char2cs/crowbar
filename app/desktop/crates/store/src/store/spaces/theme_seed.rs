use crate::model::live::State;
use crate::store::Store;

impl Store {
    pub fn paint_project(
        &self,
        id: &str,
        theme: &str,
    ) {
        self.hub.edit(|state| paint(state, id, theme));
    }
}

fn paint(
    state: &mut State,
    id: &str,
    theme: &str,
) {
    for host in &mut state.hosts {
        host.store
            .spaces
            .alter(id, |space| theme.clone_into(&mut space.theme));
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{ActiveSpace as _, ProjectId};

    use crate::model::live::Follower;
    use crate::test_support::local_store;

    #[tokio::test]
    async fn only_the_painted_space_has_the_theme() {
        let data = local_store(1);
        data.list_projects(&["a", "b"]);
        data.paint_project("a", "{}");
        let view = data.view(Follower::MAIN);
        let themes = ["a", "b"].map(|space| view.space_theme(&ProjectId::from(space)));
        assert_eq!(themes, [Some("{}".to_owned()), None]);
    }
}
