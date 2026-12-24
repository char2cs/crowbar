use protocol::PaneId;
use webview::ParentWindow;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::page::picture::freeze::Freeze;
use crate::pane_host::page::picture::frozen_page::FrozenPage;
use crate::pane_host::page::picture::page_notice::PageNotice;
use crate::pane_host::page::picture::ticket::Ticket;
use crate::pane_host::reconcile::{Overlays, VisiblePane};

fn frozen_page(
    runtime: &PaneRuntime,
    window: ParentWindow,
) -> Option<FrozenPage> {
    let (ticket, shot) = runtime.freeze.picture()?.clone();
    Some(FrozenPage {
        at: runtime.shown_at.clone()?,
        window,
        hole: runtime.hole,
        ticket,
        shot,
        settled: !matches!(runtime.freeze, Freeze::Painting(_)),
    })
}

impl PaneHost {
    #[must_use]
    pub fn notices(&self) -> async_channel::Receiver<PageNotice> {
        self.pictures.notices()
    }

    pub fn take_notice(
        &mut self,
        notice: PageNotice,
    ) -> Result<()> {
        let (PageNotice::Captured { pane, .. } | PageNotice::Revealed { pane, .. }) = &notice;
        let pane = pane.clone();
        let runtime = self.panes.get_mut(&pane);
        let Some((runtime, next)) = runtime.and_then(|runtime| {
            let next = runtime.freeze.heard(notice)?;
            Some((runtime, next))
        }) else {
            return Ok(());
        };
        runtime.freeze = next;
        self.refresh_native_visibility(&pane)
    }

    pub fn painted(
        &mut self,
        pane: &PaneId,
        ticket: Ticket,
    ) -> Result<()> {
        let runtime = self.panes.get_mut(pane);
        let Some((runtime, next)) = runtime.and_then(|runtime| {
            let next = runtime.freeze.painted(ticket)?;
            Some((runtime, next))
        }) else {
            return Ok(());
        };
        runtime.freeze = next;
        self.refresh_native_visibility(pane)
    }

    #[must_use]
    pub fn frozen_pages(&self) -> Vec<FrozenPage> {
        let placed = self
            .panes
            .iter()
            .filter_map(|(pane, runtime)| frozen_page(runtime, self.window_of(pane)?));
        placed.collect()
    }

    pub(crate) fn follow_cover(
        &mut self,
        visible: &VisiblePane,
        overlays: &Overlays,
    ) -> Result<()> {
        let pane = &visible.pane;
        let wants = !overlays.spares(Some(pane)) && overlays.covered.hides(&visible.bounds);
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        let Some(slot) = runtime.slot.and_then(|id| self.pool.get(id)) else {
            return Ok(());
        };
        let pictures = &mut self.pictures;
        let (next, asked) = match (&runtime.freeze, wants) {
            (Freeze::Live, true) => {
                let ticket = pictures.issue();
                let asked = slot.handle.capture(pictures.on_capture(pane, ticket));
                let next = asked
                    .as_ref()
                    .map_or(Freeze::Frozen(None), |()| Freeze::Capturing(ticket));
                (next, asked)
            },
            (Freeze::Thawing(_, picture), true) => (Freeze::Frozen(Some(picture.clone())), Ok(())),
            (Freeze::Capturing(_) | Freeze::Painting(_) | Freeze::Frozen(None), false) => {
                (Freeze::Live, Ok(()))
            },
            (Freeze::Frozen(Some(picture)), false) => {
                let ticket = pictures.issue();
                let asked = slot.handle.reveal(pictures.on_reveal(pane, ticket));
                let thawing = Freeze::Thawing(ticket, picture.clone());
                (asked.as_ref().map_or(Freeze::Live, |()| thawing), asked)
            },
            _ => return Ok(()),
        };
        runtime.freeze = next;
        Ok(asked?)
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;
    use webview::{Call, Snapshot, Visibility};

    use super::*;
    use crate::pane_host::reconcile::Covered;
    use crate::test_support::fixture::Fixture;
    use crate::test_support::{fixture, instance, register};

    const EVERYTHING: Overlays = Overlays {
        covered: Covered::Everything,
        cutout: None,
        spared: None,
        typing: false,
    };

    fn chat() -> PaneId {
        PaneId::new("c").unwrap()
    }

    fn shown_chat() -> Fixture {
        let mut f = fixture();
        f.sync(&[instance("c", "core.chat")], &["c"], Some("c"));
        register(&mut f, "c", "core.chat");
        f
    }

    fn under(
        f: &mut Fixture,
        overlays: Overlays,
    ) {
        f.sync_under(&[instance("c", "core.chat")], &["c"], overlays);
    }

    fn cover(f: &mut Fixture) {
        under(f, EVERYTHING);
    }

    fn uncover(f: &mut Fixture) {
        under(f, Overlays::default());
    }

    fn hear(f: &mut Fixture) {
        let notices: Vec<PageNotice> =
            std::iter::from_fn(|| f.host.notices().try_recv().ok()).collect();
        for notice in notices {
            f.host.take_notice(notice).unwrap();
        }
    }

    fn picture() -> Snapshot {
        Snapshot::new((2, 1), vec![9; 8]).unwrap()
    }

    fn answer(
        f: &mut Fixture,
        shot: Option<Snapshot>,
    ) {
        let view = f.mock.live_views()[0];
        f.mock.answer_capture(view, shot).unwrap();
        hear(f);
    }

    fn steps(
        f: &Fixture,
        from: usize,
    ) -> Vec<&'static str> {
        let calls = f.mock.calls().into_iter().skip(from);
        let named = calls.filter_map(|call| match call {
            Call::Capture { .. } => Some("capture"),
            Call::Reveal { .. } => Some("reveal"),
            Call::SetVisibility { visibility, .. } => Some(match visibility {
                Visibility::Hidden => "hide",
                Visibility::Covered => "cover",
                Visibility::Shown => "show",
            }),
            _ => None,
        });
        let mut named: Vec<&'static str> = named.collect();
        named.dedup();
        named
    }

    fn settled_pictures(f: &Fixture) -> Vec<bool> {
        f.host
            .frozen_pages()
            .iter()
            .map(|page| page.settled)
            .collect()
    }

    fn painted(f: &mut Fixture) {
        let pages = f.host.frozen_pages();
        for page in pages {
            f.host.painted(&page.at.pane, page.ticket).unwrap();
        }
    }

    fn frozen(f: &mut Fixture) {
        cover(f);
        answer(f, Some(picture()));
        painted(f);
    }

    #[test]
    fn a_covered_page_is_hidden_only_once_its_picture_is_on_screen_and_shown_before_it_goes() {
        let mut f = shown_chat();
        let start = f.mock.calls().len();
        cover(&mut f);
        assert_eq!(steps(&f, start), ["capture", "show"], "still live");
        assert!(f.host.frozen_pages().is_empty(), "nothing to draw yet");
        answer(&mut f, Some(picture()));
        assert_eq!(
            settled_pictures(&f),
            [false],
            "drawn, waiting for the frame"
        );
        let drawn = f.mock.calls().len();
        painted(&mut f);
        assert_eq!(steps(&f, drawn), ["cover"], "hidden behind its picture");
        let page = &f.host.frozen_pages()[0];
        assert_eq!((page.at.pane.clone(), page.settled), (chat(), true));
        assert_eq!(*page.shot, picture());
        let thawing = f.mock.calls().len();
        uncover(&mut f);
        assert_eq!(steps(&f, thawing), ["reveal", "show"], "live again");
        assert_eq!(
            settled_pictures(&f),
            [true],
            "the picture stays until it shows"
        );
        f.mock.finish_reveal(f.mock.live_views()[0]).unwrap();
        hear(&mut f);
        assert!(
            f.host.frozen_pages().is_empty(),
            "the picture goes after the page"
        );
    }

    type Ending = (
        &'static str,
        fn(&mut Fixture),
        &'static [&'static str],
        usize,
    );

    const ENDINGS: [Ending; 5] = [
        (
            "the overlay closes before the picture comes",
            |f| {
                cover(f);
                uncover(f);
                answer(f, Some(picture()));
            },
            &["capture", "show"],
            0,
        ),
        (
            "no picture could be drawn",
            |f| {
                cover(f);
                answer(f, None);
            },
            &["capture", "show", "cover"],
            0,
        ),
        (
            "a second overlay opens over a frozen page",
            |f| {
                frozen(f);
                cover(f);
            },
            &["capture", "show", "cover"],
            1,
        ),
        (
            "the overlay comes back while the page is being shown",
            |f| {
                frozen(f);
                uncover(f);
                cover(f);
                f.mock.finish_reveal(f.mock.live_views()[0]).unwrap();
                hear(f);
            },
            &["capture", "show", "cover", "reveal", "show", "cover"],
            1,
        ),
        (
            "the frozen pane is switched away",
            |f| {
                frozen(f);
                f.sync(&[instance("c", "core.chat")], &[], None);
            },
            &["capture", "show", "cover"],
            0,
        ),
    ];

    #[test]
    fn every_way_a_freeze_can_end_early_leaves_a_live_page_or_the_old_cover() {
        for (what, run, expected, pictures) in ENDINGS {
            let mut f = shown_chat();
            let start = f.mock.calls().len();
            run(&mut f);
            assert_eq!(steps(&f, start), expected, "{what}");
            assert_eq!(f.host.frozen_pages().len(), pictures, "{what}");
        }
    }
}
