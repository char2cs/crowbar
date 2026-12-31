use std::collections::BTreeMap;

use crate::pane_host::slot::Slot;
use crate::pane_host::slot::holder::id::Id;

#[derive(Debug, Default)]
pub(crate) struct Pool {
    slots: BTreeMap<Id, Slot>,
}

impl Pool {
    pub(crate) fn insert(
        &mut self,
        slot: Slot,
    ) -> Id {
        let id = slot.id;
        self.slots.insert(id, slot);
        id
    }

    pub(crate) fn get(
        &self,
        id: Id,
    ) -> Option<&Slot> {
        self.slots.get(&id)
    }

    pub(crate) fn get_mut(
        &mut self,
        id: Id,
    ) -> Option<&mut Slot> {
        self.slots.get_mut(&id)
    }

    pub(crate) fn slots(&self) -> impl Iterator<Item = &Slot> {
        self.slots.values()
    }

    pub(crate) fn len(&self) -> usize {
        self.slots.len()
    }

    pub(crate) fn clear(&mut self) {
        self.slots.clear();
    }

    pub(crate) fn remove(
        &mut self,
        id: Id,
    ) {
        if let Some(slot) = self.slots.remove(&id) {
            slot.owner.clear();
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use webview::{MockPlatform, ParentWindow};

    use super::*;
    use crate::pane_host::slot::holder::owner::Owner;
    use crate::test_support::blank_config;

    #[test]
    fn a_removed_slot_loses_its_owner_and_its_web_view() {
        let mock = Rc::new(MockPlatform::default());
        let host = webview::Host::with_platform(Rc::<MockPlatform>::clone(&mock));
        let config = blank_config(webview::Kind::Core);
        let handle = host.create_in(ParentWindow::X11(1), config).unwrap();
        let owner = Owner::default();
        owner.assign(protocol::PaneId::new("p").unwrap());
        let mut pool = Pool::default();
        let id = pool.insert(Slot {
            id: Id(1),
            kind: webview::Kind::Core,
            parent: ParentWindow::X11(1),
            handle,
            owner: owner.clone(),
            follows_height: false,
        });
        pool.remove(id);
        assert_eq!(owner.current(), None, "a late message is nobody's");
        assert_eq!((pool.len(), mock.live_views()), (0, Vec::new()));
    }
}
