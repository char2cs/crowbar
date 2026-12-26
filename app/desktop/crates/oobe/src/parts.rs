use std::rc::Rc;

use gpui::AnyView;

pub(crate) type Adding = Rc<dyn Fn(&str) -> bool>;

pub struct Parts {
    pub adding: Adding,
    pub colors: AnyView,
}

ui::opaque_debug!(Parts);
