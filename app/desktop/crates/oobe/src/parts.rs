use std::rc::Rc;
use std::sync::Arc;

use gpui::AnyView;
use store::SystemCheck;

pub(crate) type Adding = Rc<dyn Fn(&str) -> bool>;

pub struct Parts {
    pub check: Arc<SystemCheck>,
    pub adding: Adding,
    pub colors: AnyView,
}

ui::opaque_debug!(Parts);
