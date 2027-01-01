use protocol::{PaneId, ShellFrame};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::WindowLook;

impl PaneHost {
    pub(crate) fn send_context(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        if !self.keybindings.is_empty() {
            let bindings = self.keybindings.clone();
            self.send(pane, &ShellFrame::Keybindings { bindings })?;
        }
        let worn = self.look_of(pane).frames_since(&WindowLook::default());
        let shared = [
            self.chat_zoom_context(),
            self.settings_context(),
            self.paired_hosts_context(),
            self.held_chats_context(pane),
            self.header_context(pane),
        ];
        worn.into_iter()
            .chain(shared.into_iter().flatten())
            .try_for_each(|frame| self.send(pane, &frame))
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, ShellFrame, WindowHeader};
    use webview::ParentWindow;

    use crate::pane_host::{Keyboard, PaneWindow, VisiblePane};
    use crate::test_support::{bounds, fixture, frames_sent, instance, register};

    #[test]
    fn a_page_that_mounts_again_hears_the_window_header_it_sits_under_again() {
        let mut f = fixture();
        let header = WindowHeader {
            inset: 38.0,
            height: 42.0,
            close: false,
        };
        let shown = VisiblePane {
            header,
            ..VisiblePane::whole(
                PaneId::new("a").unwrap(),
                bounds(),
                webview::Corners::default(),
            )
        };
        let window = PaneWindow::new(ParentWindow::X11(2), vec![shown]);
        f.sync_windows(
            &[instance("a", "core.chat")],
            vec![window],
            (None, Keyboard::Pane),
        );
        register(&mut f, "a", "core.chat");
        register(&mut f, "a", "core.chat");
        let told = frames_sent(&f.mock).into_iter();
        let told = told.filter(|frame| *frame == ShellFrame::WindowHeader(header));
        assert_eq!(told.count(), 2);
    }
}
