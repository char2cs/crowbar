use std::collections::BTreeMap;
use std::sync::Arc;

use daemonapi::IdeOwner;

use crate::extensions::HostExtensions;
use crate::model::live::held::entities::Entities;
use crate::model::live::held::host::host_spec::HostSpec;
use crate::model::live::held::host::link_state::LinkState;
use crate::model::live::held::host::outage::Outage;
use crate::slots::SlotStore;

#[derive(Debug)]
pub(crate) struct HostSlot {
    pub(crate) spec: HostSpec,
    pub(crate) client: daemonapi::Client,
    pub(crate) store: Entities,
    pub(crate) slots: SlotStore,
    pub(crate) extensions: Arc<HostExtensions>,
    pub(crate) link: LinkState,
    pub(crate) outage: Outage,
    pub(crate) terminal_threads: bool,
    pub(crate) provider_icons: BTreeMap<String, String>,
    pub(crate) snapshot_failures: u32,
}

impl HostSlot {
    pub(crate) fn new(
        spec: HostSpec,
        client: daemonapi::Client,
        extensions: Arc<HostExtensions>,
    ) -> Self {
        Self {
            spec,
            client,
            store: Entities::default(),
            slots: SlotStore::default(),
            extensions,
            link: LinkState::default(),
            outage: Outage::default(),
            terminal_threads: false,
            provider_icons: BTreeMap::new(),
            snapshot_failures: 0,
        }
    }

    pub(crate) fn holds(
        &self,
        owner: &IdeOwner,
    ) -> bool {
        match owner {
            IdeOwner::Thread(thread) => self.store.threads.get(thread).is_some(),
            IdeOwner::Row { space, folder } => {
                let row = self.store.folders.get(folder);
                row.is_some_and(|row| row.space_id == *space)
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{FakeDaemon, local};

    #[test]
    fn a_new_slot_is_connecting_with_nothing_heard_and_no_terminal_agent() {
        let client = daemonapi::Client::new(FakeDaemon::shared(), local());
        let spec = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let extensions = Arc::new(HostExtensions::new(
            client.clone(),
            crate::extensions::Changed::new(|_| {}),
        ));
        let slot = HostSlot::new(spec, client, extensions);
        assert_eq!(slot.link, LinkState::Connecting);
        assert!(!slot.store.synced());
        assert!(!slot.terminal_threads);
    }
}
