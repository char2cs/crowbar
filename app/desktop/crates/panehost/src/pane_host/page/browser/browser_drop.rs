use std::path::PathBuf;

use protocol::{PaneId, ShellFrame};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::slot::HostEvent;

impl PaneHost {
    pub(crate) fn hand_drop(
        &self,
        pane: PaneId,
        paths: Vec<PathBuf>,
        (x, y): (f64, f64),
    ) -> Result<Vec<HostEvent>> {
        if self.is_browser_pane(&pane) {
            return Ok(vec![HostEvent::FilesDropped { pane, paths }]);
        }
        let paths = paths
            .iter()
            .map(|path| path.to_string_lossy().into_owned())
            .collect();
        self.send(&pane, &ShellFrame::FilesDropped { paths, x, y })?;
        Ok(Vec::new())
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use crate::test_support::{fixture, instance};

    #[test]
    fn a_file_dropped_on_a_page_stays_readable_only_until_the_page_goes_away() {
        let mut f = fixture();
        let path = f.disk.file("/drop/pic.png", b"pixels");
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let (files, pane) = (f.host.dropped.clone(), PaneId::new("p1").unwrap());
        files.grant(&pane, std::slice::from_ref(&path));
        let before = files.read(&pane, &path, 64).is_ok();
        f.sync(&[], &[], None);
        let after = files.read(&pane, &path, 64).is_ok();
        assert_eq!((before, after), (true, false), "granted, then revoked");
    }
}
