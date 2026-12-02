use std::collections::HashSet;
use std::rc::Rc;

use sidebar::{RowId, TreeShape};

use crate::panels::chats::Listed;

pub(super) struct ShownKey {
    pub(super) listed: Listed,
    pub(super) shape: TreeShape,
    pub(super) held: HashSet<RowId>,
    pub(super) draft: Option<RowId>,
}

impl ShownKey {
    pub(super) fn matches(
        &self,
        other: &Self,
    ) -> bool {
        Rc::ptr_eq(&self.listed, &other.listed)
            && self.shape == other.shape
            && self.held == other.held
            && self.draft == other.draft
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_key_matches_only_while_the_listing_shape_holds_and_draft_are_the_same(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (listed, before, after) = sidebar.update(cx, |this, _| {
            let (listed, before) = (this.listed(), this.tree.shape());
            this.tree.toggle_fold(&RowId::from("demo"));
            (listed, before, this.tree.shape())
        });
        let key =
            |listed: &Listed, shape: TreeShape, held: &[&str], draft: Option<&str>| ShownKey {
                listed: Rc::clone(listed),
                shape,
                held: held.iter().map(|id| RowId::from(*id)).collect(),
                draft: draft.map(RowId::from),
            };
        let other: Listed = Rc::from(Vec::new());
        let base = key(&listed, before, &["a"], None);
        let cases = [
            (key(&listed, before, &["a"], None), true),
            (key(&other, before, &["a"], None), false),
            (key(&listed, after, &["a"], None), false),
            (key(&listed, before, &["b"], None), false),
            (key(&listed, before, &["a"], Some("a")), false),
        ];
        for (candidate, same) in cases {
            assert_eq!(base.matches(&candidate), same);
        }
    }
}
