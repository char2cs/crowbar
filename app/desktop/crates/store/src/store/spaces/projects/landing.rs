use crate::model::live::{HostSlot, State};
use crate::model::sidebar::reads::shown;
use crate::store::Store;
use crate::store::spaces::projects::projects_load::{ProjectsLoad, load_of};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Landing {
    Home,
    Loading,
    FirstRun,
}

impl Store {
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
    slot.spec.endpoint.is_none() && slot.store.spaces.values().next().is_none()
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
            scope: "spaces".into(),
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
        data.commands(crate::model::live::Follower::MAIN)
            .dispatch(chosen)
            .unwrap();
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
        let space = r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;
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
