use layout::Layout;

use crate::panehost::core::core_panes::{chat_params, chat_type};
use crate::panehost::core::serials::Serials;
use crate::panehost::open::pane_opener::open_view_commands;

pub(crate) fn chat_layout(chat: &str) -> (Layout, Serials) {
    let mut layout = Layout::default();
    let serials = Serials::above(&layout);
    let view = (chat_type().unwrap(), chat_params(chat).unwrap());
    for command in open_view_commands(&layout, "", view, &serials).unwrap() {
        layout.apply(command).unwrap();
    }
    (layout, serials)
}
