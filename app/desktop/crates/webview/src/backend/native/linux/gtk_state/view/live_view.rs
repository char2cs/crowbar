use std::cell::Cell;
use std::rc::Rc;

use platform::Card;
use wry::WebView;

use crate::backend::native::linux::gtk_state::remembered_place::RememberedPlace;
use crate::hosted_page::view::{Corners, Kind, Visibility};

pub(crate) struct LiveView {
    pub(crate) view: WebView,
    pub(crate) kind: Kind,
    pub(crate) place: RememberedPlace,
    pub(crate) page_window: u32,
    pub(crate) parent: Rc<Cell<u32>>,
    pub(crate) shown: Cell<Visibility>,
    pub(crate) opacity: Cell<f32>,
    pub(crate) hole: Cell<Option<Card>>,
    pub(crate) corners: Cell<Corners>,
}
