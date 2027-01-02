use std::rc::Rc;

use sidebar::TreeShape;

use crate::panels::chats::Listed;
use crate::panels::chats::visible::Closing;

pub(super) struct ShownKey {
    pub(super) listed: Listed,
    pub(super) shape: TreeShape,
    pub(super) closing: Closing,
}

impl ShownKey {
    pub(super) fn matches(
        &self,
        other: &Self,
    ) -> bool {
        Rc::ptr_eq(&self.listed, &other.listed)
            && self.shape == other.shape
            && self.closing == other.closing
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    fn closing(
        fold: &str,
        row: &str,
    ) -> Closing {
        Closing {
            folds: [RowId::from(fold)].into(),
            rows: [RowId::from(row)].into(),
        }
    }

    #[gpui::test]
    fn a_key_matches_only_while_the_listing_shape_and_closing_rows_are_the_same(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (listed, before, after) = sidebar.update(cx, |this, _| {
            let (listed, before) = (this.listed(), this.tree.shape());
            this.tree.toggle_fold(&RowId::from("demo"));
            (listed, before, this.tree.shape())
        });
        let key = |listed: &Listed, shape, closing| ShownKey {
            listed: Rc::clone(listed),
            shape,
            closing,
        };
        let other: Listed = Rc::from(Vec::new());
        let base = key(&listed, before, closing("a", "c"));
        let cases = [
            (key(&listed, before, closing("a", "c")), true),
            (key(&other, before, closing("a", "c")), false),
            (key(&listed, after, closing("a", "c")), false),
            (key(&listed, before, closing("b", "c")), false),
            (key(&listed, before, closing("a", "")), false),
        ];
        for (candidate, same) in cases {
            assert_eq!(base.matches(&candidate), same);
        }
    }
}
