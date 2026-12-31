use std::path::PathBuf;

use protocol::{PaneId, RequestId, ShellFrame, WishAnswer};

use crate::error::Result;
use crate::pane_host::PaneHost;

impl PaneHost {
    pub fn answer_wish(
        &self,
        pane: &PaneId,
        id: RequestId,
        answer: WishAnswer,
    ) -> Result<()> {
        self.dropped.grant(pane, &picked_paths(&answer));
        self.send(pane, &ShellFrame::SheetAnswer { id, answer })
    }
}

fn picked_paths(answer: &WishAnswer) -> Vec<PathBuf> {
    let WishAnswer::AddFiles { files } = answer else {
        return Vec::new();
    };
    let paths = files.iter().map(|file| PathBuf::from(file.path.as_str()));
    paths.collect()
}

#[cfg(test)]
mod tests {
    use protocol::{FsPath, PickedFile};

    use super::*;
    use crate::test_support::*;

    #[test]
    fn an_answer_reaches_the_page_that_asked_and_lets_it_read_the_files_that_were_picked() {
        let mut f = fixture();
        let path = f.disk.file("/picked/pic.png", b"pixels");
        let panes = [instance("p1", "core.chat"), instance("p2", "core.chat")];
        f.sync(&panes, &["p1", "p2"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        register(&mut f, "p2", "core.chat");
        let picked = PickedFile {
            name: "pic.png".to_owned(),
            path: FsPath::new(path.to_string_lossy()).unwrap(),
            mime: "image/png".to_owned(),
            bytes: 6,
        };
        let answer = WishAnswer::AddFiles {
            files: vec![picked],
        };
        let (asking, id) = (PaneId::new("p1").unwrap(), RequestId::new(7));
        f.host.answer_wish(&asking, id, answer.clone()).unwrap();
        let answered = ShellFrame::SheetAnswer { id, answer };
        let sent = frames_sent(&f.mock).into_iter();
        assert_eq!(sent.filter(|frame| *frame == answered).count(), 1);
        let reads = |pane: &str| {
            let pane = PaneId::new(pane).unwrap();
            f.host.dropped.read(&pane, &path, 64).is_ok()
        };
        assert_eq!((reads("p1"), reads("p2")), (true, false));
    }
}
