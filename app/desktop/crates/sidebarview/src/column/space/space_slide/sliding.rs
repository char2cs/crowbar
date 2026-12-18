use std::time::Instant;

use gpui::App;
use sidebar::ProjectId;
use ui::Motion;

use crate::column::space::space_slide::SpaceBlend;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub fn space_blend(
        &self,
        cx: &App,
    ) -> Option<SpaceBlend> {
        let at = self.frame_time(cx);
        let run = self.slide.shown(at)?;
        Some(SpaceBlend {
            from: run.from.clone(),
            to: run.to.clone(),
            progress: run.progress(at),
        })
    }

    pub(crate) fn frame_time(
        &self,
        cx: &App,
    ) -> (Instant, Motion) {
        (self.clock.now(), Motion::of(cx))
    }

    pub(crate) fn follow_space(
        &mut self,
        cx: &App,
    ) {
        let (at, active) = (self.frame_time(cx), self.data.active_project());
        let data = &self.data;
        self.slide.follow(active, || data.projects(), at);
    }

    pub(crate) fn wants_slide_frame(
        &mut self,
        cx: &App,
    ) -> bool {
        let at = self.frame_time(cx);
        self.slide.wants_frame(at)
    }

    pub(crate) fn shown_spaces(
        &self,
        cx: &App,
    ) -> Vec<(ProjectId, f32)> {
        let at = self.frame_time(cx);
        if let Some(run) = self.slide.shown(at) {
            return run.places(at).into();
        }
        let active = self.data.active_project();
        active.map(|space| (space, 0.0)).into_iter().collect()
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{Entity, VisualTestContext};

    use super::*;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    const SPAN: Duration = Duration::from_millis(300);
    const HALF: Duration = Duration::from_millis(150);
    const WIDTH: f32 = 294.0;

    struct Slid<'a> {
        sidebar: Entity<Sidebar>,
        time: Rc<Cell<Instant>>,
        cx: &'a mut VisualTestContext,
    }

    impl<'a> Slid<'a> {
        fn open(cx: &'a mut TestAppContext) -> Self {
            let (_, sidebar, cx) = open(cx, with_changes_panel(DemoShell::rich()));
            let time = Rc::new(Cell::new(Instant::now()));
            let read = Rc::clone(&time);
            sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
            Self { sidebar, time, cx }
        }

        fn select(
            &mut self,
            space: &str,
        ) {
            let select = Command::SelectProject(ProjectId::from(space));
            self.sidebar
                .update(self.cx, |this, cx| this.send(select, cx));
            self.cx.run_until_parked();
        }

        fn after(
            &mut self,
            span: Duration,
        ) {
            self.time.set(self.time.get() + span);
            self.sidebar.update(self.cx, |_, cx| cx.notify());
            self.cx.run_until_parked();
        }

        fn open_overview(&mut self) {
            self.cx.update(|_, cx| cx.set_global(Motion::reduced()));
            press(self.cx, "space-button");
        }

        fn blend(&mut self) -> Option<SpaceBlend> {
            self.sidebar.read_with(self.cx, Sidebar::space_blend)
        }

        fn left(
            &mut self,
            selector: &'static str,
        ) -> Option<f32> {
            let bounds = self.cx.debug_bounds(selector)?;
            Some(f32::from(bounds.left()))
        }
    }

    fn between(
        from: &str,
        to: &str,
        progress: f32,
    ) -> SpaceBlend {
        SpaceBlend {
            from: from.into(),
            to: to.into(),
            progress,
        }
    }

    #[gpui::test]
    fn the_trees_slide_a_full_width_apart(cx: &mut TestAppContext) {
        let mut slid = Slid::open(cx);
        slid.select("website");
        assert_eq!(slid.left("space-pane-inv"), Some(0.0), "outgoing at 0ms");
        assert_eq!(slid.left("space-pane-website"), Some(WIDTH), "incoming");
        slid.after(SPAN);
        assert_eq!(slid.left("space-pane-inv"), None, "gone");
        assert_eq!(slid.left("space-pane-website"), Some(0.0), "at rest");
    }

    #[gpui::test]
    fn the_blend_runs_from_zero_to_one_then_ends(cx: &mut TestAppContext) {
        let mut slid = Slid::open(cx);
        assert_eq!(slid.blend(), None, "nothing to blend at first");
        slid.select("website");
        assert_eq!(slid.blend(), Some(between("inv", "website", 0.0)));
        slid.after(HALF);
        let halfway = between("inv", "website", 0.888);
        assert_eq!(slid.blend(), Some(halfway), "Zen's curve");
        slid.after(HALF);
        assert_eq!(slid.blend(), None);
    }

    #[gpui::test]
    fn a_switch_during_a_slide_restarts_from_the_current_target(cx: &mut TestAppContext) {
        let mut slid = Slid::open(cx);
        slid.select("website");
        slid.after(HALF);
        slid.select("api");
        assert_eq!(slid.blend(), Some(between("website", "api", 0.0)));
    }

    #[gpui::test]
    fn picking_from_the_overview_does_not_slide(cx: &mut TestAppContext) {
        let cases = [(true, "space-row-website"), (false, "space-quick-website")];
        for (listed, picked) in cases {
            let mut slid = Slid::open(&mut *cx);
            listed.then(|| slid.open_overview());
            press(slid.cx, picked);
            assert_eq!(slid.blend().is_none(), listed, "{picked}");
            let outgoing = slid.left("space-pane-inv");
            assert_eq!(outgoing.is_none(), listed, "{picked}");
        }
    }

    #[gpui::test]
    fn a_host_change_snaps(cx: &mut TestAppContext) {
        let mut slid = Slid::open(cx);
        slid.select("elsewhere");
        assert_eq!(slid.blend(), None, "to a space this host does not list");
        slid.select("website");
        assert_eq!(slid.blend(), None, "from a space this host does not list");
    }

    #[gpui::test]
    fn reduced_motion_snaps(cx: &mut TestAppContext) {
        let mut slid = Slid::open(cx);
        slid.cx.update(|_, cx| cx.set_global(Motion::reduced()));
        slid.select("website");
        assert_eq!(slid.blend(), None);
        assert_eq!(slid.left("space-pane-website"), Some(0.0));
    }

    fn button_width(slid: &mut Slid<'_>) -> f32 {
        let button = slid.cx.debug_bounds("space-button").expect("the button");
        f32::from(button.size.width)
    }

    #[gpui::test]
    fn the_space_button_widens_with_the_slide_instead_of_snapping(cx: &mut TestAppContext) {
        let mut slid = Slid::open(cx);
        let first = button_width(&mut slid);
        slid.select("website");
        let starting = button_width(&mut slid);
        slid.after(HALF);
        let halfway = button_width(&mut slid);
        slid.after(HALF);
        let last = button_width(&mut slid);
        assert!(
            (last - first).abs() > 1.0,
            "two names of different widths: {first}"
        );
        assert!(
            (starting - first).abs() < 0.1,
            "as it starts: {starting} {first}"
        );
        let share = (halfway - first) / (last - first);
        assert!((0.8..0.95).contains(&share), "{first} {halfway} {last}");
    }

    #[gpui::test]
    fn in_files_and_panel_modes_only_the_space_name_slides(cx: &mut TestAppContext) {
        for mode in [Mode::Files, changes_mode()] {
            let mut slid = Slid::open(&mut *cx);
            slid.sidebar
                .update(slid.cx, |this, cx| this.set_mode(mode.clone(), cx));
            slid.cx.run_until_parked();
            let bar = slid.left("mode-bar");
            slid.select("website");
            assert!(slid.blend().is_some(), "{mode:?}: the colours still blend");
            assert_eq!(slid.left("space-pane-website"), None, "{mode:?}");
            assert_eq!(slid.left("mode-bar"), bar, "{mode:?}: the bar is still");
            let button = slid.cx.debug_bounds("space-button").expect("the button");
            let faces = ["space-face-inv", "space-face-website"].map(|face| slid.left(face));
            let wanted = [button.left(), button.right()].map(|x| Some(f32::from(x)));
            assert_eq!(faces, wanted, "{mode:?}: out and in");
        }
    }
}
