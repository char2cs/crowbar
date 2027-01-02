use gpui::WeakEntity;
use panehost::MenuAsk;
use protocol::{DocumentPath, PaneId};
use sheet::Frame;

use crate::terminal_page::TerminalPage;
use crate::workspace::file::carried::upload::Upload;
use crate::workspace::file::file_inquiry::FileInquiry;
use crate::workspace::question::edit::Edit;

#[derive(Debug)]
pub(crate) enum Inquiry {
    Unsaved(PaneId),
    Recreate(PaneId),
    Name(PaneId, Option<DocumentPath>),
    Line(PaneId),
    File(FileInquiry),
    Upload(Upload),
    Link {
        pane: PaneId,
        url: String,
        at: sheet::Point,
    },
    PageMenu(MenuAsk),
    EditFile {
        pane: PaneId,
        around: Frame,
        offered: Vec<Edit>,
    },
    EditTerminal {
        page: WeakEntity<TerminalPage>,
        at: (f32, f32),
        offered: Vec<Edit>,
    },
}
