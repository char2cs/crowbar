use std::collections::HashMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::HostId;
use tokio::sync::broadcast;

use crate::host::hosts::HostRegistry;
use crate::transport::remote::link::host_event::HostEvent;
use crate::transport::remote::link::host_link::HostLink;
use crate::transport::remote::link::standing::Standing;

const EVENT_BACKLOG: usize = 64;

#[derive(Debug)]
pub(crate) struct HostLinks {
    registry: Arc<HostRegistry>,
    standings: Mutex<HashMap<HostId, Standing>>,
    events: broadcast::Sender<HostEvent>,
}

impl HostLinks {
    pub(crate) fn new(registry: Arc<HostRegistry>) -> Self {
        let (events, _) = broadcast::channel(EVENT_BACKLOG);
        Self {
            registry,
            standings: Mutex::default(),
            events,
        }
    }

    pub(crate) fn follow(&self) -> broadcast::Receiver<HostEvent> {
        self.events.subscribe()
    }

    pub(crate) fn standing(
        &self,
        host: &HostId,
    ) -> Standing {
        self.lock().get(host).copied().unwrap_or_default()
    }

    pub(crate) fn answered(
        &self,
        host: &HostId,
        link: HostLink,
    ) -> Standing {
        self.change(host, |now| now.answered(link))
    }

    pub(crate) fn failed(
        &self,
        host: &HostId,
        since: Standing,
        link: HostLink,
    ) {
        self.change(host, |now| now.failed(since, link));
    }

    pub(crate) fn lost(
        &self,
        host: &HostId,
        since: Standing,
    ) {
        self.change(host, |now| now.lost(since));
    }

    pub(crate) fn called_again(
        &self,
        host: &HostId,
    ) {
        self.change(host, Standing::called_again);
    }

    pub(crate) fn forget(
        &self,
        host: &HostId,
    ) {
        self.lock().remove(host);
    }

    fn change(
        &self,
        host: &HostId,
        next: impl FnOnce(Standing) -> Standing,
    ) -> Standing {
        let mut standings = self.lock();
        if self.registry.get(host).is_none() {
            return Standing::default();
        }
        let before = standings.get(host).copied().unwrap_or_default();
        let after = next(before);
        standings.insert(host.clone(), after);
        if after.link != before.link {
            self.announce(host, after.link);
        }
        after
    }

    fn announce(
        &self,
        host: &HostId,
        link: Option<HostLink>,
    ) {
        let Some(link) = link else {
            return;
        };
        let host = host.clone();
        if let Err(unheard) = self.events.send(HostEvent { host, link }) {
            tracing::trace!("nobody follows the host links: {unheard}");
        }
    }

    fn lock(&self) -> MutexGuard<'_, HashMap<HostId, Standing>> {
        self.standings
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::Endpoint;

    type Story = fn(&HostLinks, &HostId);

    struct Case {
        what: &'static str,
        story: Story,
        told: &'static [HostLink],
    }

    const CASES: [Case; 5] = [
        Case {
            what: "what a removed host still says is not told",
            story: |links, host| {
                let since = links.answered(host, HostLink::Connected);
                links.registry.remove_blocking(host).unwrap();
                links.forget(host);
                links.failed(host, Standing::default(), HostLink::Unreachable);
                links.lost(host, since);
                links.called_again(host);
                links.answered(host, HostLink::Connected);
            },
            told: &[HostLink::Connected],
        },
        Case {
            what: "the same answer is told once",
            story: |links, host| {
                links.answered(host, HostLink::Connected);
                links.answered(host, HostLink::Connected);
            },
            told: &[HostLink::Connected],
        },
        Case {
            what: "a failure after an answer is told",
            story: |links, host| {
                let since = links.answered(host, HostLink::Connected);
                links.failed(host, since, HostLink::Unreachable);
            },
            told: &[HostLink::Connected, HostLink::Unreachable],
        },
        Case {
            what: "a lost stream is told as reconnecting",
            story: |links, host| {
                let since = links.answered(host, HostLink::Connected);
                links.answered(host, HostLink::Connected);
                links.lost(host, since);
            },
            told: &[HostLink::Connected, HostLink::Reconnecting],
        },
        Case {
            what: "a forgotten host starts anew",
            story: |links, host| {
                links.answered(host, HostLink::KeyRefused);
                links.forget(host);
                links.answered(host, HostLink::KeyRefused);
            },
            told: &[HostLink::KeyRefused, HostLink::KeyRefused],
        },
    ];

    fn told(story: Story) -> Vec<HostLink> {
        let host = HostId::new("host-1").unwrap();
        let registry = Arc::new(HostRegistry::in_memory());
        let endpoint = Endpoint::parse("a.local:1").unwrap();
        registry.insert_blocking(host.clone(), endpoint).unwrap();
        let links = HostLinks::new(registry);
        let mut events = links.follow();
        story(&links, &host);
        std::iter::from_fn(|| events.try_recv().ok())
            .map(|event| event.link)
            .collect()
    }

    #[test]
    fn a_follower_hears_each_change_once() {
        for case in CASES {
            assert_eq!(told(case.story), case.told, "{}", case.what);
        }
    }
}
