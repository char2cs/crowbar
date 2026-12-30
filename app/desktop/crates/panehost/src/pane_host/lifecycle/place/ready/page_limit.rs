use layout::Layout;
use protocol::PaneId;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::keeps::Keeps;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::reconcile::LayoutSnapshot;

const MOST_PAGES: usize = 4;

impl PaneHost {
    pub(super) fn is_full(&self) -> bool {
        self.pool.len() >= MOST_PAGES
    }

    pub(crate) fn make_room_to_show(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<()> {
        if self.kept_ready.is_none() {
            return Ok(());
        }
        let without_page: Vec<_> = snapshot
            .shown()
            .filter_map(|shown| self.panes.get(&shown.pane))
            .filter(|runtime| runtime.slot.is_none())
            .collect();
        let can_reuse = without_page
            .iter()
            .any(|runtime| self.ready_for(&runtime.type_id).is_some());
        let new_pages = without_page.len() - usize::from(can_reuse);
        let mut may_go = self.longest_unseen(snapshot);
        if !can_reuse {
            may_go.extend(self.ready_pages());
        }
        self.make_room(new_pages, &may_go, snapshot.layout)
    }

    pub(super) fn make_room_for_one(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<()> {
        let may_go = self.longest_unseen(snapshot);
        self.make_room(1, &may_go, snapshot.layout)
    }

    fn make_room(
        &mut self,
        new_pages: usize,
        may_go: &[PaneId],
        layout: &Layout,
    ) -> Result<()> {
        let too_many = (self.pool.len() + new_pages).saturating_sub(MOST_PAGES);
        may_go
            .iter()
            .take(too_many)
            .try_for_each(|pane| self.close(pane, layout))
    }

    fn longest_unseen(
        &self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Vec<PaneId> {
        let may_go = |id: &PaneId, runtime: &PaneRuntime| {
            runtime.slot.is_some() && runtime.keeps == Keeps::Content && !snapshot.lists(id)
        };
        let mut unseen: Vec<_> = self
            .panes
            .iter()
            .filter(|(id, runtime)| may_go(id, runtime))
            .collect();
        unseen.sort_by_key(|(_, runtime)| runtime.last_shown);
        unseen.into_iter().map(|(id, _)| id.clone()).collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{Fixture, fixture, instance, register};
    use protocol::PaneTypeId;

    const REVIEW: &str = "ext.git.review";
    const BOARD: &str = "ext.git.board";
    const CHAT: &str = "core.chat";
    const PANES: [(&str, &str); 7] = [
        ("c1", CHAT),
        ("r1", REVIEW),
        ("r2", REVIEW),
        ("r3", REVIEW),
        ("v1", BOARD),
        ("v2", BOARD),
        ("v3", BOARD),
    ];

    fn show(
        f: &mut Fixture,
        ids: &[&str],
    ) {
        let panes = PANES.map(|(id, type_id)| instance(id, type_id));
        f.sync(&panes, ids, ids.first().copied());
        for (id, type_id) in PANES.iter().filter(|(id, _)| ids.contains(id)) {
            register(f, id, type_id);
        }
    }

    fn has_page(
        f: &Fixture,
        id: &str,
    ) -> bool {
        let pane = PaneId::new(id).unwrap();
        f.host.panes.get(&pane).is_some_and(|r| r.slot.is_some())
    }

    #[test]
    fn four_pages_live_at_most_and_the_longest_unseen_goes_first() {
        let mut f = fixture();
        f.host.keep_ready(PaneTypeId::new(CHAT).unwrap());
        for id in ["c1", "r1", "v1", "r2", "v2"] {
            show(&mut f, &[id]);
            assert!(f.host.web_view_count() <= MOST_PAGES, "{id}");
        }
        let kept = ["r1", "v1", "r2", "v2"].map(|id| has_page(&f, id));
        assert_eq!(kept, [false, true, true, true]);
        assert_eq!(f.host.ready_pages().len(), 1, "one is ready");
    }

    #[test]
    fn the_empty_page_makes_room_when_four_are_seen() {
        let mut f = fixture();
        f.host.keep_ready(PaneTypeId::new(CHAT).unwrap());
        let seen = ["c1", "r1", "r2", "r3"];
        show(&mut f, &seen[..3]);
        assert_eq!(f.host.ready_pages().len(), 1, "three are seen");
        show(&mut f, &seen);
        assert_eq!(f.host.web_view_count(), MOST_PAGES);
        assert!(seen.iter().all(|id| has_page(&f, id)));
        assert!(f.host.ready_pages().is_empty(), "four are seen");
    }
}
