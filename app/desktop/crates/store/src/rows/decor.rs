use std::collections::BTreeSet;

use slotview::Action;

use crate::live::HostSlot;
use crate::live::IconCache;
use crate::slots::{Decoration, SlotStore, Target};

pub(crate) struct Decor<'a> {
    pub(crate) icons: &'a IconCache,
    space: &'a str,
    slots: &'a SlotStore,
    off: BTreeSet<String>,
    declared: Vec<Action>,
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
        Self::new((space, &slot.slots, icons), off).declaring(slot.extensions.row_actions())
    }

    #[must_use]
    pub(crate) fn declaring(
        self,
        declared: Vec<Action>,
    ) -> Self {
        Self { declared, ..self }
    }

    pub(crate) fn declared(
        &self,
        owner: &str,
    ) -> Vec<Action> {
        self.declared
            .iter()
            .filter(|action| action.extension == owner)
            .cloned()
            .collect()
    }

    pub(crate) fn extensions(&self) -> Vec<&str> {
        let names = self.declared.iter().map(|action| action.extension.as_str());
        names.fold(Vec::new(), |mut seen, name| {
            seen.retain(|known| *known != name);
            seen.push(name);
            seen
        })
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
            declared: Vec::new(),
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

    #[test]
    fn declared_actions_are_listed_by_their_extension() {
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let declared = Action::read_all(
            r#"[{"id":"git.lock","placement":"menu","on":"stated","label":"Lock"}]"#,
        )
        .unwrap_or_default()
        .into_iter()
        .map(|action| action.of_extension("git", "Git"))
        .collect();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::new()).declaring(declared);
        assert_eq!(decor.declared("git").len(), 1);
        assert_eq!(decor.declared("user"), []);
        assert_eq!(decor.extensions(), ["git"]);
    }
}
