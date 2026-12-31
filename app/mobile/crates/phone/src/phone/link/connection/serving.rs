use protocol::{ExtensionStatus, HostId, PairedHost};
use serde_json::Value;
use store::extensions::{PageCall, SlotAction, ThreadSlots, ViewTarget};
use store::{Follower, Outcome};

use crate::phone::link::connection::Connection;
use crate::phone::shown::ports::pages::Pages;

impl Pages for Connection {
    fn hosts(&self) -> Vec<PairedHost> {
        pagefeed::page_hosts(&self.store.paired_hosts())
    }

    fn agents(&self) -> u64 {
        self.settings.agents_revision()
    }

    fn slots(
        &self,
        thread: &str,
    ) -> Option<ThreadSlots> {
        self.store.thread_slots(thread)
    }

    fn thread_view(
        &self,
        thread: &str,
    ) -> Option<ViewTarget> {
        self.store.thread_view(thread)
    }

    fn folder_view(
        &self,
        folder: &str,
    ) -> Option<ViewTarget> {
        self.store.folder_view(folder)
    }

    fn departed(&self) -> Vec<String> {
        self.store.take_departed_chats()
    }

    fn statuses(
        &self,
        host: &HostId,
    ) -> Vec<ExtensionStatus> {
        self.store.page_statuses(host)
    }

    fn call(
        &self,
        space: &str,
        asked: PageCall,
    ) {
        self.store.run_page_action(space, asked);
    }

    fn follow_dialog(
        &self,
        asked: (&str, Option<&str>),
        pane: Option<&str>,
        then: &Value,
    ) -> Option<Outcome> {
        self.store.follow_dialog(asked, pane, then)
    }

    fn act(
        &self,
        (pane, thread): (&str, &str),
        action: &SlotAction,
    ) -> bool {
        let asked = (pane, thread, Follower::MAIN);
        self.store.run_slot_action(asked, action)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::phone::shown::test_support::linked::started;

    #[test]
    fn the_pages_hear_of_the_paired_hosts_and_of_no_thread_that_is_not_there() {
        let connection = started(&["studio"]);
        let hosts = Pages::hosts(&connection);
        let named: Vec<_> = hosts.iter().map(|host| host.id.as_str()).collect();
        assert_eq!(named, ["studio"]);
        assert_eq!(connection.agents(), 0);
        assert_eq!(connection.slots("gone"), None);
        assert_eq!(connection.departed(), [""; 0]);
        assert_eq!(connection.statuses(&HostId::new("studio").unwrap()), []);
        let action = SlotAction {
            extension: "git".to_owned(),
            action: "git.pull".to_owned(),
            params: std::collections::BTreeMap::new(),
        };
        assert!(!connection.act(("p1", "gone"), &action));
    }
}
