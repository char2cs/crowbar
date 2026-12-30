use std::collections::HashSet;
use std::rc::Rc;

use sidebar::{RowId, TreeShape};

use crate::panels::chats::Listed;

pub(super) struct ShownKey {
    pub(super) listed: Listed,
    pub(super) shape: TreeShape,
    pub(super) held: HashSet<RowId>,
}

impl ShownKey {
    pub(super) fn matches(
        &self,
        other: &Self,
    ) -> bool {
        Rc::ptr_eq(&self.listed, &other.listed)
            && self.shape == other.shape
            && self.held == other.held
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::plain;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_key_matches_only_while_the_listing_shape_and_held_rows_are_the_same(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (listed, before, after) = sidebar.update(cx, |this, _| {
            let (listed, before) = (this.listed(), this.tree.shape());
            this.tree.toggle_fold(&plain("demo"));
            (listed, before, this.tree.shape())
        });
        let key = |listed: &Listed, shape: TreeShape, held: &[&str]| ShownKey {
            listed: Rc::clone(listed),
            shape,
            held: held.iter().map(|id| RowId::from(*id)).collect(),
        };
        let other: Listed = Rc::from(Vec::new());
        let base = key(&listed, before, &["a"]);
        let cases = [
            (key(&listed, before, &["a"]), true),
            (key(&other, before, &["a"]), false),
            (key(&listed, after, &["a"]), false),
            (key(&listed, before, &["b"]), false),
        ];
        for (candidate, same) in cases {
            assert_eq!(base.matches(&candidate), same);
        }
    }
}
