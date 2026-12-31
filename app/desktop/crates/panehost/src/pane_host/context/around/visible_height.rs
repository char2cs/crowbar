use protocol::{PaneId, ShellFrame, VisibleHeight};
use webview::{Bounds, KeyboardMotion, Placement};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::VisiblePane;
use crate::pane_host::slot::HostEvent;

impl PaneHost {
    pub fn move_with_keyboard(
        &mut self,
        visible: &VisiblePane,
        motion: KeyboardMotion,
    ) -> Result<()> {
        let pane = &visible.pane;
        let shown = self.panes.get_mut(pane);
        let Some(runtime) = shown.filter(|runtime| runtime.slot.is_some()) else {
            return Ok(());
        };
        runtime.shown_at = Some(visible.clone());
        self.tell_height(pane, motion.seconds)?;
        let placement = self.placement_of(visible);
        Ok(self.handle(pane)?.place_with_keyboard(placement, motion)?)
    }

    pub(crate) fn follows_height(
        &mut self,
        pane: &PaneId,
    ) -> Result<Vec<HostEvent>> {
        let slot = self.panes.get(pane).and_then(|runtime| runtime.slot);
        if let Some(slot) = slot.and_then(|slot| self.pool.get_mut(slot)) {
            slot.follows_height = true;
        }
        let shown = self.panes.get(pane).and_then(|held| held.shown_at.as_ref());
        let covered =
            shown.filter(|visible| visible.keyboard.is_some_and(|keyboard| keyboard > 0.0));
        if let Some(visible) = covered {
            self.handle(pane)?.place(self.placement_of(visible))?;
        }
        self.tell_height(pane, 0.0)?;
        Ok(Vec::new())
    }

    pub(crate) fn placement_of(
        &self,
        visible: &VisiblePane,
    ) -> Placement {
        let covered = visible.keyboard.filter(|_| self.is_follower(&visible.pane));
        let page = visible.page;
        let whole = Bounds {
            height: page.height + covered.unwrap_or_default(),
            ..page
        };
        Placement {
            page: whole.on_whole_points(),
            ..visible.placement()
        }
    }

    pub(crate) fn tell_height(
        &mut self,
        pane: &PaneId,
        seconds: f64,
    ) -> Result<()> {
        let is_follower = self.is_follower(pane);
        let runtime = self.panes.get_mut(pane);
        let Some(runtime) = runtime.filter(|held| is_follower && held.is_mounted()) else {
            return Ok(());
        };
        let Some(visible) = runtime.shown_at.as_ref().and_then(height_of) else {
            return Ok(());
        };
        if runtime.told_height == Some(visible) {
            return Ok(());
        }
        runtime.told_height = Some(visible);
        let duration = narrowed(seconds);
        self.send(
            pane,
            &ShellFrame::VisibleHeight(VisibleHeight {
                duration,
                ..visible
            }),
        )
    }

    fn is_follower(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.slot_of(pane).is_ok_and(|slot| slot.follows_height)
    }
}

fn height_of(visible: &VisiblePane) -> Option<VisibleHeight> {
    let covered = visible.keyboard?;
    Some(VisibleHeight {
        height: narrowed(visible.placement().page.height),
        duration: 0.0,
        keyboard: covered > 0.0,
    })
}

#[expect(
    clippy::cast_possible_truncation,
    reason = "a height on the screen and its seconds fit an f32"
)]
fn narrowed(length: f64) -> f32 {
    length as f32
}

#[cfg(test)]
mod tests {
    use webview::{Call, Corners, ParentWindow};

    use super::*;
    use crate::pane_host::reconcile::{LayoutSnapshot, PaneWindow};
    use crate::test_support::*;

    const CHAT: &str = "core.chat";
    const FOLLOWS: &str = r#"{"sdk":1,"kind":"visible.height.follow"}"#;
    const MOTION: KeyboardMotion = KeyboardMotion {
        seconds: 0.25,
        curve: 7,
    };
    const WHOLE: f64 = 800.0;
    const COVERED: f64 = 300.0;

    fn at(keyboard: Option<f64>) -> VisiblePane {
        let bounds = Bounds {
            height: WHOLE - keyboard.unwrap_or_default(),
            ..bounds()
        };
        VisiblePane {
            keyboard,
            ..VisiblePane::whole(PaneId::new("p1").unwrap(), bounds, Corners::default())
        }
    }

    fn show(
        f: &mut Fixture,
        keyboard: Option<f64>,
    ) {
        let window = PaneWindow::new(ParentWindow::X11(1), vec![at(keyboard)]);
        let layout = f.layout.clone();
        let report = f.host.sync(&LayoutSnapshot::from_layout(&layout, window));
        assert!(report.failure.is_none(), "{:?}", report.failure);
    }

    fn opened(keyboard: Option<f64>) -> Fixture {
        let mut f = fixture();
        f.sync(&[instance("p1", CHAT)], &["p1"], Some("p1"));
        show(&mut f, keyboard);
        f
    }

    fn heights(f: &Fixture) -> Vec<(f32, f32, bool)> {
        let told = frames_sent(&f.mock).into_iter();
        let told = told.filter_map(|frame| match frame {
            ShellFrame::VisibleHeight(told) => Some((told.height, told.duration, told.keyboard)),
            _ => None,
        });
        told.collect()
    }

    fn placed(f: &Fixture) -> (f64, f64) {
        let calls = f.mock.calls().into_iter().rev();
        let mut places = calls.filter_map(|call| match call {
            Call::Place { placement, .. } | Call::PlaceWithKeyboard { placement, .. } => {
                Some((placement.page.height, placement.clip.height))
            },
            _ => None,
        });
        places.next().expect("the page was placed")
    }

    #[test]
    fn only_a_page_that_follows_the_height_keeps_its_size_and_is_told() {
        let shrunk = WHOLE - COVERED;
        let cases = [
            (
                Some(FOLLOWS),
                WHOLE,
                vec![(800.0, 0.0, false), (500.0, 0.25, true)],
            ),
            (None, shrunk, Vec::new()),
        ];
        for (says, page, told) in cases {
            let mut f = opened(Some(0.0));
            says.map(|frame| f.post("p1", frame));
            register(&mut f, "p1", CHAT);
            let moved = f.host.move_with_keyboard(&at(Some(COVERED)), MOTION);
            assert!(moved.is_ok(), "{says:?}: {moved:?}");
            assert_eq!(placed(&f), (page, shrunk), "{says:?}: with the keyboard");
            show(&mut f, Some(COVERED));
            assert_eq!(placed(&f), (page, shrunk), "{says:?}: and after it");
            assert_eq!(heights(&f), told, "{says:?}");
        }
    }

    #[test]
    fn a_page_that_loads_while_the_keyboard_is_up_gets_its_size_when_it_speaks() {
        let mut f = opened(Some(COVERED));
        assert_eq!(placed(&f), (WHOLE - COVERED, WHOLE - COVERED));
        f.post("p1", FOLLOWS);
        assert_eq!(placed(&f), (WHOLE, WHOLE - COVERED));
        assert_eq!(heights(&f), [], "not mounted yet");
        register(&mut f, "p1", CHAT);
        assert_eq!(heights(&f), [(500.0, 0.0, true)]);
        f.load_again("p1", CHAT);
        assert_eq!(
            heights(&f).len(),
            2,
            "a page that loads again knows nothing"
        );
    }

    #[test]
    fn a_shell_without_a_keyboard_on_the_screen_tells_nothing() {
        let mut f = opened(None);
        let before = f.mock.calls().len();
        f.post("p1", FOLLOWS);
        assert_eq!(f.mock.calls().len(), before, "nor is the page moved");
        register(&mut f, "p1", CHAT);
        assert_eq!(heights(&f), []);
        assert_eq!(placed(&f), (WHOLE, WHOLE));
    }
}
