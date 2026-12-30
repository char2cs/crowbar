use gpui::FocusHandle;
use settings::PageId;

use crate::interaction::ShownReview;

#[derive(Debug, Clone)]
pub(crate) struct OpenedDialog {
    pub(crate) shown: ShownReview,
    pub(crate) extension: String,
    pub(crate) page: PageId,
    pub(crate) host: Option<String>,
    pub(crate) back: Option<FocusHandle>,
}
