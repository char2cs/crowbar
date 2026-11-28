use std::rc::Rc;
use std::sync::Arc;

use gpui::AnyView;
use store::SystemCheck;

pub(crate) type Adding = Rc<dyn Fn(&str) -> bool>;

/// What the first-run screens are made of.
pub struct Parts {
    /// The prerequisite probes shown on the system check.
    pub check: Arc<SystemCheck>,
    /// Whether a space is being made from a folder.
    pub adding: Adding,
    /// The colour editor of the space to be made.
    pub colors: AnyView,
}

ui::opaque_debug!(Parts);
