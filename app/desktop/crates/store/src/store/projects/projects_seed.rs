use daemonapi::Frame;

use crate::live::ChatRecord;
use crate::live::HostSlot;
use crate::live::HostSpec;
use crate::live::LinkState;
use crate::live::PROJECTS_SCOPE;
use crate::live::ProjectRecord;
use crate::live::State;
use crate::live::WorkspaceRecord;
use crate::store::Store;

impl Store {
    /// Lists `ids` as projects of this computer, each named by its id and with
    /// the home workspace `{id}-home`.
    pub fn list_projects(
        &self,
        ids: &[&str],
    ) {
        self.hub.edit(|state| list(state, ids));
    }

    /// Takes this computer's project list as arrived, with nothing more in it.
    pub fn sync_projects(&self) {
        self.hub.edit(sync);
    }

    /// Follows a paired host `id` that is online and whose project list arrived
    /// empty.
    pub fn pair_empty_host(
        &self,
        id: &str,
    ) {
        self.hub.edit(|state| pair_empty(state, id));
    }

    /// Lists `chat` in the home workspace of `project`, under `title`.
    pub fn list_chat(
        &self,
        (project, chat): (&str, &str),
        title: &str,
    ) {
        let record = ChatRecord {
            id: chat.to_owned(),
            project_id: project.to_owned(),
            workspace_id: home_of(project).id,
            title: title.to_owned(),
            ..ChatRecord::default()
        };
        self.hub.edit(|state| put_chat(state, record.clone()));
    }

    pub fn list_repo_chat(
        &self,
        (project, chat): (&str, &str),
        repo: &str,
    ) {
        let record = ChatRecord {
            id: chat.to_owned(),
            project_id: project.to_owned(),
            workspace_id: home_of(project).id,
            repo_id: repo.to_owned(),
            ..ChatRecord::default()
        };
        self.hub.edit(|state| put_chat(state, record.clone()));
    }
}

fn sync(state: &mut State) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.store.apply(synced());
}

fn synced() -> Frame {
    Frame::Synced {
        scope: PROJECTS_SCOPE.into(),
        unread: Vec::new(),
    }
}

fn pair_empty(
    state: &mut State,
    id: &str,
) {
    let Some(client) = state.local_client() else {
        return;
    };
    let spec = HostSpec {
        id: id.to_owned(),
        name: id.to_owned(),
        endpoint: Some(id.to_owned()),
    };
    let mut slot = HostSlot::new(spec, client);
    slot.store.apply(synced());
    slot.link = LinkState::Live;
    state.add_host(slot);
}

fn put_chat(
    state: &mut State,
    record: ChatRecord,
) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.store.chats.put(&record.id.clone(), 1, record);
}

fn list(
    state: &mut State,
    ids: &[&str],
) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.snapshot_failures = 0;
    for (&id, order) in ids.iter().zip(0..) {
        host.store.projects.put(id, 1, named(id, order));
        let home = home_of(id);
        host.store.workspaces.put(&home.id.clone(), 1, home);
    }
}

fn home_of(project: &str) -> WorkspaceRecord {
    WorkspaceRecord {
        id: format!("{project}-home"),
        project_id: project.to_owned(),
        ..WorkspaceRecord::default()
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
    use crate::store::{ProjectsLoad, Store};
    use crate::test_support::local_store;

    #[tokio::test]
    async fn listed_projects_lead_with_the_first_until_one_is_chosen() {
        let data = local_store(1);
        data.list_projects(&["b", "a"]);
        assert_eq!(data.active_project(), Some("b".to_owned()));
    }

    type Arrival = fn(&Store);

    fn load_after_a_failure(arrive: Arrival) -> ProjectsLoad {
        let data = local_store(1);
        data.lose_projects_snapshot();
        data.lose_projects_snapshot();
        arrive(&data);
        data.projects_load()
    }

    #[tokio::test]
    async fn listing_or_syncing_the_projects_ends_a_failed_load() {
        let listed = load_after_a_failure(|data| data.list_projects(&["a"]));
        let synced = load_after_a_failure(Store::sync_projects);
        assert_eq!(
            [listed, synced],
            [ProjectsLoad::Loading, ProjectsLoad::Loaded]
        );
    }
}
