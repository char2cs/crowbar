use std::collections::BTreeSet;

use crate::live::HostSlot;
use crate::live::IconCache;
use crate::slots::{Decoration, SlotStore, Target};

pub(crate) struct Decor<'a> {
    pub(crate) icons: &'a IconCache,
    space: &'a str,
    slots: &'a SlotStore,
    off: BTreeSet<String>,
}

impl<'a> Decor<'a> {
    pub(crate) fn of(
        slot: &'a HostSlot,
        space: &'a str,
        icons: &'a IconCache,
    ) -> Self {
        let off = slot
            .extensions
            .rows()
            .into_iter()
            .filter(|row| !row.enabled())
            .map(|row| row.id)
            .collect();
        Self::new((space, &slot.slots, icons), off)
    }

    pub(crate) fn new(
        (space, slots, icons): (&'a str, &'a SlotStore, &'a IconCache),
        off: BTreeSet<String>,
    ) -> Self {
        Self {
            icons,
            space,
            slots,
            off,
        }
    }

    pub(crate) fn is_off(
        &self,
        owner: &str,
    ) -> bool {
        self.off.contains(owner)
    }

    pub(crate) fn items(
        &self,
        target: &Target,
        surface: &str,
    ) -> Vec<Decoration> {
        self.slots.items(self.space, target, surface)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_an_owner_in_the_off_set_is_off() {
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::from(["git".to_owned()]));
        assert!(decor.is_off("git"));
        assert!(!decor.is_off("user"));
    }
}
