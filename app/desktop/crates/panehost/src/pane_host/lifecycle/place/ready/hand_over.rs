use layout::Layout;
use protocol::PaneId;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::keeps::Keeps;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::reconcile::Failures;
use crate::pane_host::slot::{HostEvent, Id};
use crate::scheme::Assignment;

impl PaneHost {
    pub(crate) fn hand_over(
        &mut self,
        from: &PaneId,
        to: &PaneId,
    ) -> Result<()> {
        let Some(giver) = self.panes.get_mut(from) else {
            return Ok(());
        };
        let Some(slot) = giver.slot else {
            return Ok(());
        };
        giver.detach();
        self.dropped.revoke(from);
        if let Some(taker) = self.panes.get_mut(to) {
            taker.slot = Some(slot);
            taker.phase = PanePhase::Empty;
        }
        self.readdress(slot, to)
    }

    fn readdress(
        &self,
        slot: Id,
        pane: &PaneId,
    ) -> Result<()> {
        let Some(slot) = self.pool.get(slot) else {
            return Ok(());
        };
        let view = slot.handle.id();
        self.revoke_relay(view);
        if let Some(before) = self.origins.get(view) {
            let pane = pane.clone();
            self.origins.set(view, Assignment { pane, ..before });
        }
        let generation = slot.owner.assign(pane.clone());
        let runtime = self.panes.get(pane);
        if let Some(pane_type) = runtime.and_then(|held| self.registry.get(&held.type_id)) {
            slot.handle
                .readdress(&self.address_of(pane_type, generation))?;
        }
        Ok(slot
            .handle
            .eval(&format!("window.__crowbarReaddress({generation})"))?)
    }

    pub(crate) fn mount_handed_over(
        &mut self,
        layout: &Layout,
        events: &mut Vec<HostEvent>,
        failures: &mut Failures,
    ) {
        let waiting: Vec<_> = self
            .panes
            .iter()
            .filter(|(_, runtime)| runtime.keeps == Keeps::Content)
            .filter(|(_, runtime)| runtime.phase == PanePhase::Empty)
            .map(|(id, runtime)| (id.clone(), runtime.type_id.clone()))
            .collect();
        for (pane, type_id) in waiting {
            let mounted = self.registered(pane, &type_id, layout);
            failures.note(mounted.map(|mounted| events.extend(mounted)));
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneOrigin, PaneTypeId};

    use super::*;
    use crate::test_support::{Fixture, fixture, instance, register};

    const CHAT: &str = "core.chat";
    const TITLE: &str = r#"{"sdk":1,"kind":"pane.setTitle","title":"Late"}"#;
    const CASES: [&str; 2] = [TITLE, r#"{"sdk":1,"kind":"pane.setDirty","dirty":true}"#];

    fn sync(
        f: &mut Fixture,
        id: &str,
    ) -> Vec<HostEvent> {
        let panes = ["t1", "t2", "t3"].map(|id| instance(id, CHAT));
        f.sync(&panes, &[id], Some(id))
    }

    fn opened() -> Fixture {
        let mut f = fixture();
        f.host.keep_ready(PaneTypeId::new(CHAT).unwrap());
        sync(&mut f, "t1");
        register(&mut f, "t1", CHAT);
        let ready = f.host.panes.keys().find(|id| id.as_str() != "t1");
        let ready = ready.unwrap().as_str().to_owned();
        register(&mut f, &ready, CHAT);
        f
    }

    #[test]
    fn a_handed_page_mounts_with_its_new_thread_and_speaks_for_it() {
        let mut f = opened();
        let pane = PaneId::new("t2").unwrap();
        let events = sync(&mut f, "t2");
        assert!(events.contains(&HostEvent::Mounted { pane: pane.clone() }));
        let said = f.post("t2", TITLE);
        assert!(
            matches!(&said[..], [HostEvent::TitleChanged { pane: from, .. }] if *from == pane),
            "{said:?}"
        );
    }

    #[test]
    fn what_a_page_still_says_about_its_old_thread_reaches_nobody() {
        let mut f = opened();
        let late_cases = CASES.map(|frame| f.envelope("t1", frame));
        let page = f.view_of("t1");
        sync(&mut f, "t2");
        sync(&mut f, "t3");
        assert_eq!(f.view_of("t3"), page);
        for message in late_cases {
            f.mock.simulate_ipc(page, &message).unwrap();
            assert_eq!(f.delivered(), Vec::new(), "{message}");
        }
    }

    #[test]
    fn a_page_asks_the_computer_in_the_name_of_its_new_thread() {
        let mut f = opened();
        sync(&mut f, "t2");
        let assigned = f.host.origins.get(f.view_of("t2")).unwrap();
        assert_eq!(assigned.pane.as_str(), "t2");
        assert_eq!(assigned.origin, PaneOrigin::Core);
        let revoked = f.revoked.panes();
        assert!(
            revoked.iter().any(|pane| pane.as_str() == "t1"),
            "{revoked:?}"
        );
    }

    #[test]
    fn a_page_that_loads_again_shows_its_new_thread_again() {
        let mut f = opened();
        sync(&mut f, "t2");
        let events = f.load_again("t2", CHAT);
        let pane = PaneId::new("t2").unwrap();
        assert!(events.contains(&HostEvent::Mounted { pane }), "{events:?}");
    }
}
