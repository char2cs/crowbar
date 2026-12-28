use gpui::FocusHandle;
use settings::PageId;

use crate::interaction::DialogContent;

#[derive(Debug, Clone)]
pub(crate) struct OpenedDialog {
    pub(crate) content: DialogContent,
    pub(crate) extension: String,
    pub(crate) page: PageId,
    pub(crate) host: Option<String>,
    pub(crate) back: Option<FocusHandle>,
}
