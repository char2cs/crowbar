mod dialog_cover;
mod dialog_event;
mod dialog_frame;
mod dialog_view;
mod hearing;
mod running;
#[cfg(test)]
pub(crate) mod test_support;

use gpui::{Entity, Subscription};
use settings::PageId;

use crate::phone::shown::phone_view::dialog::dialog_view::DialogView;

#[derive(Debug)]
pub(crate) struct Dialog {
    view: Entity<DialogView>,
    settings: Option<PageId>,
    is_asked: bool,
    asks_the_page: bool,
    _heard: Subscription,
}
