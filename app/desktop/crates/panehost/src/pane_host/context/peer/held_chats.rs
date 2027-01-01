use layout::Layout;
use protocol::{PaneId, ShellFrame};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::panehost::find::open_chats::held_chats;

impl PaneHost {
    pub(crate) fn tell_held_chats(
        &mut self,
        layout: &Layout,
    ) -> Result<()> {
        let held = held_chats(layout);
        if self.around.held_chats == held {
            return Ok(());
        }
        self.around.held_chats = held;
        let mounted = self.panes.iter().filter(|(_, page)| page.is_mounted());
        mounted
            .filter_map(|(id, _)| Some((id, self.held_chats_context(id)?)))
            .try_for_each(|(id, frame)| self.send(id, &frame))
    }

    pub(crate) fn held_chats_context(
        &self,
        pane: &PaneId,
    ) -> Option<ShellFrame> {
        let page = self.panes.get(pane)?;
        page.type_id.is_chat().then(|| ShellFrame::ChatsHeld {
            chats: self.around.held_chats.iter().cloned().collect(),
        })
    }
}

#[cfg(test)]
mod tests {
    use protocol::ShellFrame;

    use crate::test_support::*;

    fn told(f: &Fixture) -> Vec<Vec<String>> {
        let frames = frames_sent(&f.mock).into_iter();
        let chats = frames.filter_map(|frame| match frame {
            ShellFrame::ChatsHeld { chats } => Some(chats),
            _ => None,
        });
        chats.collect()
    }

    #[test]
    fn a_chat_page_hears_which_chats_are_held_on_mount_and_once_per_change() {
        let mut f = fixture();
        let chat = |id| instance(id, "core.chat");
        let draft = [chat("draft-a")];
        f.sync(&draft, &["draft-a"], Some("draft-a"));
        assert_eq!(told(&f), Vec::<Vec<String>>::new(), "not mounted yet");
        register(&mut f, "draft-a", "core.chat");
        f.sync(&draft, &["draft-a"], Some("draft-a"));
        f.sync(
            &[chat("draft-a"), chat("t1")],
            &["draft-a"],
            Some("draft-a"),
        );
        assert_eq!(told(&f), [vec!["draft-a"], vec!["draft-a", "t1"]]);
    }

    #[test]
    fn another_page_is_not_told() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.editor")], &["p1"], Some("p1"));
        register(&mut f, "p1", "core.editor");
        assert_eq!(told(&f), Vec::<Vec<String>>::new());
    }
}
