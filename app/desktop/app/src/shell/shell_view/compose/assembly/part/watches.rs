use std::cell::RefCell;
use std::path::PathBuf;
use std::rc::Rc;

use gpui::WeakFocusHandle;

#[derive(Default)]
pub(crate) struct Watches {
    pub(crate) keymap: Option<settings::Subscription>,
    pub(crate) appearance: Option<settings::Subscription>,
    pub(crate) pane_settings: Option<settings::Subscription>,
    pub(crate) review_marks: Option<PathBuf>,
    pub(crate) pane_keyboards: Rc<RefCell<Vec<WeakFocusHandle>>>,
}
