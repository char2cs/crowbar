use protocol::{PaneFrame, PaneId, ShellFrame, WindowHeader};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::slot::HostEvent;

impl PaneHost {
    pub(crate) fn tell_header(
        &self,
        pane: &PaneId,
        before: WindowHeader,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get(pane) else {
            return Ok(());
        };
        let header = runtime.header();
        if header == before || !runtime.is_mounted() {
            return Ok(());
        }
        self.send(pane, &ShellFrame::WindowHeader(header))
    }

    pub(crate) fn header_context(
        &self,
        pane: &PaneId,
    ) -> Option<ShellFrame> {
        let header = self.panes.get(pane)?.header();
        (header != WindowHeader::default()).then_some(ShellFrame::WindowHeader(header))
    }

    pub(crate) fn window_asked(
        &self,
        pane: PaneId,
        frame: &PaneFrame,
    ) -> Result<Vec<HostEvent>> {
        let header = self.panes.get(&pane).map(PaneRuntime::header);
        let header = header.unwrap_or_default();
        match frame {
            PaneFrame::WindowMove if header.height > 0.0 => {
                self.slot_of(&pane)?.handle.move_window()?;
                Ok(Vec::new())
            },
            PaneFrame::WindowClose if header.close => {
                Ok(vec![HostEvent::WindowCloseAsked { pane }])
            },
            _ => Ok(Vec::new()),
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneFrame, PaneId, ShellFrame, WindowHeader};
    use webview::{Call, ParentWindow};

    use crate::pane_host::slot::HostEvent;
    use crate::pane_host::{Keyboard, PaneWindow, VisiblePane};
    use crate::test_support::{Fixture, bounds, fixture, frames_sent, instance, register};

    const CORNER: WindowHeader = WindowHeader {
        inset: 38.0,
        height: 42.0,
        close: true,
    };
    const FLOAT: ParentWindow = ParentWindow::X11(2);

    fn headed(
        f: &mut Fixture,
        header: WindowHeader,
    ) {
        let pane = PaneId::new("a").unwrap();
        let shown = VisiblePane {
            header,
            ..VisiblePane::whole(pane, bounds(), webview::Corners::default())
        };
        let panes = [instance("a", "core.chat")];
        let window = PaneWindow::new(FLOAT, vec![shown]);
        f.sync_windows(&panes, vec![window], (None, Keyboard::Pane));
    }

    fn headers(f: &Fixture) -> Vec<WindowHeader> {
        let sent = frames_sent(&f.mock).into_iter();
        let told = sent.filter_map(|frame| match frame {
            ShellFrame::WindowHeader(header) => Some(header),
            _ => None,
        });
        told.collect()
    }

    #[test]
    fn a_page_hears_its_window_header_when_it_mounts_and_then_only_when_it_changes() {
        let mut f = fixture();
        headed(&mut f, CORNER);
        assert!(headers(&f).is_empty(), "nothing before the page listens");
        register(&mut f, "a", "core.chat");
        assert_eq!(headers(&f), [CORNER], "on mount");
        headed(&mut f, CORNER);
        assert_eq!(headers(&f), [CORNER], "unchanged, untold");
        headed(&mut f, WindowHeader::default());
        assert_eq!(headers(&f), [CORNER, WindowHeader::default()], "left it");
    }

    #[test]
    fn a_page_away_from_the_window_top_is_never_told_of_a_header() {
        let mut f = fixture();
        headed(&mut f, WindowHeader::default());
        register(&mut f, "a", "core.chat");
        assert_eq!(headers(&f), [] as [WindowHeader; 0]);
    }

    fn acts(
        header: WindowHeader,
        asked: &PaneFrame,
    ) -> (usize, Vec<HostEvent>) {
        let mut f = fixture();
        headed(&mut f, header);
        register(&mut f, "a", "core.chat");
        let frame = protocol::encode(asked).unwrap();
        let heard = f.post("a", &frame);
        let moved = f.mock.calls().into_iter();
        let moved = moved.filter(|call| matches!(call, Call::MoveWindow { .. }));
        (moved.count(), heard)
    }

    #[test]
    fn only_a_window_header_moves_its_window_and_only_the_one_with_the_button_closes_it() {
        let pane = PaneId::new("a").unwrap();
        let asked = vec![HostEvent::WindowCloseAsked { pane }];
        let beside = WindowHeader {
            inset: 0.0,
            close: false,
            ..CORNER
        };
        let (moves, closes) = (&PaneFrame::WindowMove, &PaneFrame::WindowClose);
        let cases = [
            ("the corner header moves", CORNER, moves, (1, vec![])),
            ("a top header moves", beside, moves, (1, vec![])),
            (
                "a pane below does not",
                WindowHeader::default(),
                moves,
                (0, vec![]),
            ),
            ("the corner header closes", CORNER, closes, (0, asked)),
            ("a top header has no button", beside, closes, (0, vec![])),
        ];
        for (what, header, asked, expected) in cases {
            assert_eq!(acts(header, asked), expected, "{what}");
        }
    }
}
