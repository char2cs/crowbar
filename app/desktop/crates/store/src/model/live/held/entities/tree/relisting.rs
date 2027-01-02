use std::collections::BTreeSet;

use crate::model::live::held::SPACES_SCOPE;
use crate::model::live::held::entities::Entities;
use crate::model::live::held::entities::tree::tree_scopes::is_tree_scope;

impl Entities {
    pub(crate) fn owe_list(&mut self) {
        self.is_owing = true;
    }

    pub(crate) fn relist(
        &mut self,
        wanted: &BTreeSet<String>,
    ) -> Vec<String> {
        if !std::mem::take(&mut self.is_owing) {
            return Vec::new();
        }
        let held = wanted.iter().filter(|scope| self.trees.is_whole(scope));
        let mut asked: Vec<String> = held.cloned().collect();
        for scope in &asked {
            self.trees.reopen(scope);
        }
        if self.fresh.is_none() {
            self.begin_snapshot();
            asked.insert(0, SPACES_SCOPE.to_owned());
        }
        asked
    }

    pub(crate) fn is_whole(
        &self,
        scopes: &BTreeSet<String>,
    ) -> bool {
        let mut trees = scopes.iter().filter(|scope| is_tree_scope(scope));
        let is_listing = self.is_owing || self.fresh.is_some();
        !is_listing && trees.all(|scope| self.trees.is_whole(scope))
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;

    const OPERATIONS: &str = "operations";
    const TREE: &str = "space:p";

    fn wanted() -> BTreeSet<String> {
        [OPERATIONS, TREE, "files:t"].map(str::to_owned).into()
    }

    fn synced(scope: &str) -> Frame {
        Frame::Synced {
            scope: scope.to_owned(),
            unread: Vec::new(),
        }
    }

    fn hear(
        store: &mut Entities,
        scopes: &[&str],
    ) {
        for scope in scopes {
            store.apply(synced(scope));
        }
    }

    fn whole() -> Entities {
        let mut store = Entities::default();
        store.begin_snapshot();
        hear(&mut store, &ALL);
        store
    }

    const ALL: [&str; 3] = [SPACES_SCOPE, OPERATIONS, TREE];

    type Case = (&'static str, fn(&mut Entities), &'static [&'static str]);

    const CASES: [Case; 5] = [
        ("nothing is owed", |_| {}, &[]),
        ("an owed list is asked for whole", Entities::owe_list, &ALL),
        ("once", owed_and_asked, &[]),
        (
            "what is on its way is not asked for again",
            owed_while_the_tree_comes,
            &[SPACES_SCOPE, OPERATIONS],
        ),
        (
            "a connection that ends settles what was owed",
            owed_when_the_link_broke,
            &[],
        ),
    ];

    fn owed_and_asked(store: &mut Entities) {
        store.owe_list();
        store.relist(&wanted());
    }

    fn owed_while_the_tree_comes(store: &mut Entities) {
        store.tree_closed(TREE);
        store.owe_list();
    }

    fn owed_when_the_link_broke(store: &mut Entities) {
        store.owe_list();
        store.abandon_snapshot();
        store.begin_snapshot();
    }

    #[test]
    fn an_owed_list_is_whole_when_all_of_it_came_anew() {
        for (name, play, asked) in CASES {
            let mut store = whole();
            play(&mut store);
            assert_eq!(
                store.is_whole(&wanted()),
                name == "nothing is owed",
                "{name}"
            );
            assert_eq!(store.relist(&wanted()), asked, "{name}");
            hear(&mut store, &ALL);
            assert!(store.is_whole(&wanted()), "{name}");
        }
    }
}
