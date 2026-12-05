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

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use crate::test_support::{fixture, instance};

    #[test]
    fn a_file_dropped_on_a_page_stays_readable_only_until_the_page_goes_away() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("pic.png");
        std::fs::write(&path, b"pixels").unwrap();
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let (files, pane) = (f.host.dropped.clone(), PaneId::new("p1").unwrap());
        files.grant(&pane, std::slice::from_ref(&path));
        let before = files.read(&pane, &path, 64).is_ok();
        f.sync(&[], &[], None);
        let after = files.read(&pane, &path, 64).is_ok();
        assert_eq!((before, after), (true, false), "granted, then revoked");
    }
}
