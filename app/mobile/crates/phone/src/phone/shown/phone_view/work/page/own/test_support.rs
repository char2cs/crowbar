use gpui::{TestAppContext, px};
use store::extensions::ViewTarget;

use crate::phone::route::Route;
use crate::phone::shown::test_support::desk::BOARD;
use crate::phone::shown::test_support::opened::{Opened, open};

pub(super) const FOLDER: &str = "folder";
pub(super) const ROW: &str = "row inv folder";

#[derive(Clone, Copy, PartialEq, Eq)]
pub(super) enum Standing {
    On,
    Off,
}

pub(super) fn with_a_page(
    opened: &mut Opened,
    standing: Standing,
) {
    opened.desk.viewed.set(Some(FOLDER));
    own_the_page((opened, FOLDER), standing);
}

pub(super) fn own_the_page(
    (opened, row): (&mut Opened, &str),
    standing: Standing,
) {
    let view = ViewTarget {
        extension: "flows".to_owned(),
        name: "Flows".to_owned(),
        view: BOARD.to_owned(),
        on: standing == Standing::On,
    };
    let owned = (row.to_owned(), view);
    opened.web.view.replace(Some(owned));
    opened.change();
}

pub(super) fn unopened(cx: &mut TestAppContext) -> Opened {
    open(cx, (Route::default(), px(402.0)))
}
