use crate::model::live::State;
use crate::store::Store;

const PERSISTENT: u32 = 2;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ProjectsLoad {
    Loaded,
    Loading,
    Failed,
}

impl Store {
    pub fn projects_load(&self) -> ProjectsLoad {
        self.hub.read(load_of)
    }

    pub fn local_spaces_synced(&self) -> bool {
        self.hub.read(|state| {
            let mut hosts = state.hosts.iter();
            let local = hosts.find(|slot| slot.spec.endpoint.is_none());
            local.is_some_and(|slot| slot.store.synced())
        })
    }

    pub fn retry_projects(&self) {
        let host = self.hub.edit(|state| {
            let slot = state
                .hosts
                .iter_mut()
                .find(|slot| slot.spec.endpoint.is_none())?;
            slot.snapshot_failures = 0;
            Some(slot.spec.id.clone())
        });
        if let Some(host) = host {
            self.fleet
                .steer(Some(&host), crate::model::live::StreamControl::Resubscribe);
            self.fleet.redial(&host);
        }
    }
}

pub(super) fn load_of(state: &State) -> ProjectsLoad {
    let Some(slot) = state.hosts.iter().find(|slot| slot.spec.endpoint.is_none()) else {
        return ProjectsLoad::Loaded;
    };
    if slot.store.synced() {
        return ProjectsLoad::Loaded;
    }
    if slot.snapshot_failures >= PERSISTENT {
        return ProjectsLoad::Failed;
    }
    ProjectsLoad::Loading
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;
    use crate::test_support::{FakeDaemon, local_store, local_store_over};

    const YIELDS: usize = 1000;

    #[derive(Debug, Clone, Copy, PartialEq, Eq)]
    enum Step {
        Lose,
        Retry,
        Sync,
    }

    fn lose(state: &mut State) {
        state.begin_snapshot("local");
        state.lose_snapshot("local");
    }

    fn sync(state: &mut State) {
        let synced = Frame::Synced {
            scope: "spaces".into(),
            unread: Vec::new(),
        };
        state.apply("local", synced);
    }

    fn take(
        data: &Store,
        step: Step,
    ) {
        match step {
            Step::Lose => data.hub.edit(lose),
            Step::Retry => data.retry_projects(),
            Step::Sync => data.hub.edit(sync),
        }
    }

    fn load_after(steps: &[Step]) -> ProjectsLoad {
        let data = local_store(1);
        for step in steps {
            take(&data, *step);
        }
        data.projects_load()
    }

    #[tokio::test]
    async fn a_snapshot_lost_twice_in_a_row_fails_until_retried_or_synced() {
        use Step::{Lose, Retry, Sync};
        let cases: [(&[Step], ProjectsLoad); 5] = [
            (&[], ProjectsLoad::Loading),
            (&[Lose], ProjectsLoad::Loading),
            (&[Lose, Lose], ProjectsLoad::Failed),
            (&[Lose, Lose, Retry], ProjectsLoad::Loading),
            (&[Lose, Lose, Sync], ProjectsLoad::Loaded),
        ];
        let seen = cases.map(|(steps, _)| (steps, load_after(steps)));
        assert_eq!(seen, cases);
        assert_eq!(local_store(0).projects_load(), ProjectsLoad::Loaded);
        assert!(!local_store(0).local_spaces_synced(), "no local host");
        let data = local_store(1);
        assert!(!data.local_spaces_synced(), "not yet");
        take(&data, Sync);
        assert!(data.local_spaces_synced());
    }

    async fn yield_until_dialled(
        daemon: &FakeDaemon,
        before: usize,
    ) {
        let mut left = YIELDS;
        while daemon.seen().len() == before && left > 0 {
            left -= 1;
            tokio::task::yield_now().await;
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_retry_and_a_ready_engine_dial_at_once_instead_of_waiting_out_the_backoff() {
        let wakes: [(&str, fn(&Store)); 2] = [
            ("retry", Store::retry_projects),
            ("ready", Store::dial_local),
        ];
        for (name, wake) in wakes {
            assert!(dials_at_once(wake).await, "{name}");
        }
    }

    async fn dials_at_once(wake: fn(&Store)) -> bool {
        let daemon = FakeDaemon::shared();
        let data = local_store_over(std::sync::Arc::clone(&daemon));
        tokio::time::sleep(std::time::Duration::from_secs(100)).await;
        let dialled = daemon.seen().len();
        let woken = tokio::time::Instant::now();
        wake(&data);
        yield_until_dialled(&daemon, dialled).await;
        daemon.seen().len() > dialled && woken.elapsed().is_zero()
    }
}
