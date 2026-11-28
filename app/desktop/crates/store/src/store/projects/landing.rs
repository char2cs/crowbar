use crate::live::{HostSlot, State};
use crate::reads::shown;
use crate::store::Store;
use crate::store::projects::projects_load::{ProjectsLoad, load_of};

/// Where the window lands.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Landing {
    /// The shell itself.
    Home,
    /// Nothing yet: this computer's space list is still on its way.
    Loading,
    /// This computer lists no space and no host is paired.
    FirstRun,
}

impl Store {
    /// Where the window lands. A paired host being looked at is never held back,
    /// so its empty list cannot hide the sidebar that leaves it.
    #[must_use]
    pub fn landing(&self) -> Landing {
        self.hub.read(landing_of)
    }
}

fn landing_of(state: &State) -> Landing {
    if !shown(state).is_some_and(is_this_computer_with_no_space) {
        return Landing::Home;
    }
    match load_of(state) {
        ProjectsLoad::Loading => Landing::Loading,
        ProjectsLoad::Loaded if state.hosts.len() == 1 => Landing::FirstRun,
        ProjectsLoad::Loaded | ProjectsLoad::Failed => Landing::Home,
    }
}

fn is_this_computer_with_no_space(slot: &HostSlot) -> bool {
    slot.spec.endpoint.is_none() && slot.store.projects.values().next().is_none()
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use sidebar::{Command, HostId, Sink as _};

    use super::*;
    use crate::test_support::{local_store, paired_store};

    type Step = fn(&Store);

    fn sync(
        data: &Store,
        host: &str,
    ) {
        let synced = Frame::Synced {
            scope: "projects".into(),
            unread: Vec::new(),
        };
        data.hub.edit(|state| state.apply(host, synced));
    }

    fn sync_local(data: &Store) {
        sync(data, "local");
    }

    fn sync_box(data: &Store) {
        sync(data, "box");
    }

    fn view_box(data: &Store) {
        let chosen = Command::SelectHost(HostId::from("box"));
        data.commands().dispatch(chosen).unwrap();
    }

    fn lose(state: &mut State) {
        state.begin_snapshot("local");
        state.lose_snapshot("local");
    }

    fn lose_local_twice(data: &Store) {
        data.hub.edit(lose);
        data.hub.edit(lose);
    }

    fn list_a_space(data: &Store) {
        let space = r#"{"t":"entity","scope":"projects","kind":"project","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;
        let frame = Frame::decode(space).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
    }

    fn landed(
        data: &Store,
        steps: &[Step],
    ) -> Landing {
        for step in steps {
            step(data);
        }
        data.landing()
    }

    #[tokio::test]
    async fn this_computer_alone_decides_a_first_run() {
        const CASES: [(&[Step], Landing); 4] = [
            (&[], Landing::Loading),
            (&[sync_local], Landing::FirstRun),
            (&[lose_local_twice], Landing::Home),
            (&[list_a_space], Landing::Home),
        ];
        let seen = CASES.map(|(steps, _)| landed(&local_store(1), steps));
        assert_eq!(seen, CASES.map(|(_, expected)| expected));
        assert_eq!(local_store(0).landing(), Landing::Home);
    }

    #[tokio::test]
    async fn a_paired_host_ends_first_runs_and_is_never_held_back() {
        const CASES: [(&[Step], Landing); 5] = [
            (&[], Landing::Loading),
            (&[sync_local], Landing::Home),
            (&[sync_local, sync_box, view_box], Landing::Home),
            (&[view_box], Landing::Home),
            (&[list_a_space, sync_box, view_box], Landing::Home),
        ];
        let seen = CASES.map(|(steps, _)| landed(&paired_store("box"), steps));
        assert_eq!(seen, CASES.map(|(_, expected)| expected));
    }
}
