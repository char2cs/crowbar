use daemonapi::Frame;

use crate::model::live::FolderRecord;
use crate::model::live::HostSlot;
use crate::model::live::HostSpec;
use crate::model::live::LinkState;
use crate::model::live::SPACES_SCOPE;
use crate::model::live::SpaceRecord;
use crate::model::live::State;
use crate::model::live::ThreadRecord;
use crate::store::Store;

impl Store {
    pub fn list_projects(
        &self,
        ids: &[&str],
    ) {
        self.hub.edit(|state| list(state, ids));
    }

    pub fn sync_projects(&self) {
        self.hub.edit(sync);
    }

    pub fn pair_host(
        &self,
        id: &str,
        spaces: &[&str],
    ) {
        self.hub.edit(|state| pair(state, (id, spaces)));
    }

    pub fn list_chat(
        &self,
        (project, chat): (&str, &str),
        title: &str,
    ) {
        let record = ThreadRecord {
            title: title.to_owned(),
            ..thread((project, chat))
        };
        self.hub.edit(|state| put_thread(state, record.clone()));
    }

    pub fn list_folded_folder(
        &self,
        (project, folder): (&str, &str),
    ) {
        let mut record = FolderRecord {
            id: folder.to_owned(),
            space_id: project.to_owned(),
            ..FolderRecord::default()
        };
        record.options.folded = true;
        self.hub.edit(|state| put_folder(state, record.clone()));
    }

    pub fn list_repo_chat(
        &self,
        (project, chat): (&str, &str),
        repo: &str,
    ) {
        let record = ThreadRecord {
            folder_id: repo.to_owned(),
            ..thread((project, chat))
        };
        self.hub.edit(|state| put_thread(state, record.clone()));
    }
}

fn thread((space, thread): (&str, &str)) -> ThreadRecord {
    ThreadRecord {
        thread: thread.to_owned(),
        space_id: space.to_owned(),
        ..ThreadRecord::default()
    }
}

fn sync(state: &mut State) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.store.apply(synced(SPACES_SCOPE));
}

fn synced(scope: &str) -> Frame {
    Frame::Synced {
        scope: scope.into(),
        unread: Vec::new(),
    }
}

fn pair(
    state: &mut State,
    (id, spaces): (&str, &[&str]),
) {
    let Some(client) = state.local_client() else {
        return;
    };
    let spec = HostSpec {
        id: id.to_owned(),
        name: id.to_owned(),
        endpoint: Some(id.to_owned()),
    };
    let extensions = std::sync::Arc::new(crate::extensions::HostExtensions::new(
        client.clone(),
        crate::extensions::Changed::new(|_| {}),
    ));
    let mut slot = HostSlot::new(spec, client, extensions);
    for (&space, order) in spaces.iter().zip(0..) {
        slot.store.spaces.put(space, 1, named(space, order));
    }
    slot.store.apply(synced(SPACES_SCOPE));
    slot.link = LinkState::Live;
    state.add_host(slot);
}

fn put_thread(
    state: &mut State,
    record: ThreadRecord,
) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.store.threads.put(&record.thread.clone(), 1, record);
}

fn put_folder(
    state: &mut State,
    record: FolderRecord,
) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.store.folders.put(&record.id.clone(), 1, record);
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
        host.store.spaces.put(id, 1, named(id, order));
        host.store.apply(synced(&format!("space:{id}")));
    }
}

fn named(
    id: &str,
    order: i64,
) -> SpaceRecord {
    SpaceRecord {
        id: id.to_owned(),
        name: id.to_owned(),
        order,
        ..SpaceRecord::default()
    }
}

#[cfg(test)]
mod tests {
    use crate::store::{ProjectsLoad, Store};
    use crate::test_support::local_store;
    use sidebar::{HostId, HostSpaces as _, ScopeSync};

    #[tokio::test]
    async fn listed_projects_lead_with_the_first_until_one_is_chosen() {
        let data = local_store(1);
        data.list_projects(&["b", "a"]);
        data.sync_projects();
        assert_eq!(data.active_project(), Some("b".to_owned()));
        let host = HostId::from("local");
        assert_eq!(
            data.view(crate::model::live::Follower::MAIN).sync_on(&host),
            ScopeSync::Ready
        );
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
