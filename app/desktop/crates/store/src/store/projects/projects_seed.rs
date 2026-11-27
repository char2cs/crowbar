use crate::live::ProjectRecord;
use crate::live::State;
use crate::store::Store;

impl Store {
    /// Lists `ids` as projects of this computer, each named by its id.
    pub fn list_projects(
        &self,
        ids: &[&str],
    ) {
        self.hub.edit(|state| list(state, ids));
    }
}

fn list(
    state: &mut State,
    ids: &[&str],
) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    for (&id, order) in ids.iter().zip(0..) {
        host.store.projects.put(id, 1, named(id, order));
    }
}

fn named(
    id: &str,
    order: i64,
) -> ProjectRecord {
    ProjectRecord {
        id: id.to_owned(),
        name: id.to_owned(),
        order,
        ..ProjectRecord::default()
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::local_store;

    #[tokio::test]
    async fn listed_projects_lead_with_the_first_until_one_is_chosen() {
        let data = local_store(1);
        data.list_projects(&["b", "a"]);
        assert_eq!(data.active_project(), Some("b".to_owned()));
    }
}
