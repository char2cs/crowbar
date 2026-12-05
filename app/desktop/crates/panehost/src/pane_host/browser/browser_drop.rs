use std::path::PathBuf;

use protocol::ShellFrame;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::slot::{HostEvent, IpcMessage, drop_frame, is_browser};

impl PaneHost {
    pub(crate) fn hand_drop(
        &self,
        message: &IpcMessage,
    ) -> Option<Result<Vec<HostEvent>>> {
        let frame = drop_frame(message)?;
        let pane = &message.pane;
        let browser = self
            .panes
            .get(pane)
            .is_some_and(|runtime| is_browser(&runtime.type_id));
        let ShellFrame::FilesDropped { paths, .. } = &frame else {
            return None;
        };
        if !browser {
            return Some(self.send(pane, &frame).map(|()| Vec::new()));
        }
        let paths = paths.iter().map(PathBuf::from).collect();
        Some(Ok(vec![HostEvent::FilesDropped {
            pane: pane.clone(),
            paths,
        }]))
    }
}
