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
            self.dropped.grant(pane, paths);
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

    use crate::catalog::PaneLifecycle;
    use crate::scheme::DroppedFiles;
    use crate::slot::IpcMessage;
    use crate::test_support::{Fixture, browser_at, fixture, instance, pane_type};

    fn drop_on(
        f: &mut Fixture,
        pane: &str,
        path: &std::path::Path,
    ) {
        let paths = serde_json::json!([path.display().to_string()]);
        let text = serde_json::json!({ "sdk": 1, "kind": "shell.files-dropped", "paths": paths, "x": 1, "y": 2 });
        let pane = PaneId::new(pane).unwrap();
        f.ipc(IpcMessage {
            pane,
            text: text.to_string(),
        });
    }

    fn readable(
        files: &DroppedFiles,
        pane: &str,
        path: &std::path::Path,
    ) -> bool {
        files.read(&PaneId::new(pane).unwrap(), path, 64).is_ok()
    }

    #[test]
    fn a_file_dropped_on_a_page_is_readable_by_that_page_until_it_goes_away() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("pic.png");
        std::fs::write(&path, b"pixels").unwrap();
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::KeepAlive))
            .unwrap();
        let panes = [
            instance("p1", "core.chat"),
            browser_at("b1", "https://a.test/"),
        ];
        f.sync(&panes, &["p1", "b1"], Some("p1"));
        let files = f.host.dropped.clone();
        drop_on(&mut f, "p1", &path);
        drop_on(&mut f, "b1", &path);
        let before = (readable(&files, "p1", &path), readable(&files, "b1", &path));
        f.sync(&[], &[], None);
        let after = readable(&files, "p1", &path);
        assert_eq!(
            (before, after),
            ((true, false), false),
            "granted, then revoked"
        );
    }
}
