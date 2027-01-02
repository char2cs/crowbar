use std::time::Duration;

use gpui::{Context, Pixels, Point, Task, Window, px};
use sidebar::{DropSpot, EdgeScroll, FileDrop};

use crate::files_page::FilesPage;
use crate::workspace::file::offering::ROOT;

const DWELL: Duration = Duration::from_millis(640);

impl FilesPage {
    pub(crate) fn follow_the_finger(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.aim(cx);
        if self.scroll_the_edge() {
            window.request_animation_frame();
        }
    }

    pub(super) fn aim(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        let Some(at) = self.carried.as_ref().map(|carried| carried.at) else {
            return;
        };
        let spot = self.spot_at(at);
        let Some(carried) = &mut self.carried else {
            return;
        };
        if !carried.turns_to(spot) {
            return;
        }
        let folded = carried.target().and_then(FileDrop::unfolds);
        let folded = folded.map(str::to_owned);
        let unfolding = folded.map(|path| Self::rest_on(path, cx));
        carried.unfolding = unfolding;
    }

    fn rest_on(
        path: String,
        cx: &Context<'_, Self>,
    ) -> Task<()> {
        cx.spawn(async move |this, cx| {
            cx.background_executor().timer(DWELL).await;
            this.update(cx, |this, cx| this.unfold(&path, cx))
                .unwrap_or_else(|error| tracing::debug!(%error, "closed while carrying"));
        })
    }

    fn spot_at(
        &self,
        at: Point<Pixels>,
    ) -> Option<DropSpot> {
        let frames = self.frames.borrow();
        let under = frames.iter().find(|(_, _, frame)| frame.contains(&at));
        let Some((path, kind, _)) = under else {
            return self.scroll.bounds().contains(&at).then_some(DropSpot::Root);
        };
        if path == ROOT.0 {
            return Some(DropSpot::Root);
        }
        Some(DropSpot::Row {
            path: path.clone(),
            kind: *kind,
        })
    }

    fn unfold(
        &self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(cx, |workspace, cx| workspace.toggle_folder(path, cx));
    }

    fn scroll_the_edge(&self) -> bool {
        let bounds = self.scroll.bounds();
        let at = self.carried.as_ref().map(|carried| carried.at);
        let Some(at) = at.filter(|at| bounds.contains(at)) else {
            return false;
        };
        let edges = EdgeScroll::between((bounds.top().into(), bounds.bottom().into()));
        let was = self.scroll.offset();
        let y = was.y - px(edges.pull(at.y.into()));
        let y = y.clamp(-self.scroll.max_offset().y, px(0.0));
        self.scroll.set_offset(gpui::point(was.x, y));
        y != was.y
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Phase;

    use super::DWELL;
    use crate::test_support::folder::many_files;
    use crate::test_support::screen::Screen;

    const README: &str = "file README.md";
    const SRC: &str = "file src";
    const INSIDE: &str = "file src/lib.rs";

    #[gpui::test]
    fn a_folder_opens_when_a_file_rests_on_it(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.press(SRC);
        screen.carry_file(README, README, Phase::Began);
        for (onto, is_open) in [(README, false), (SRC, true)] {
            screen.carry_file(README, onto, Phase::Moved);
            screen.let_pass(DWELL / 2);
            screen.carry_file(README, onto, Phase::Moved);
            screen.let_pass(DWELL / 2);
            assert_eq!(screen.is_seen(INSIDE), is_open, "{onto}");
        }
        screen.let_pass(DWELL * 2);
        assert!(screen.is_seen(INSIDE), "it stays open");
    }

    #[gpui::test]
    fn the_list_scrolls_under_a_file_held_at_its_edge(cx: &mut TestAppContext) {
        let mut screen = Screen::with_files(cx, many_files(200));
        screen.turn_to_files();
        let last = format!("file {}", screen.files().last().unwrap());
        let first = screen.files()[0].clone();
        screen.carry_file(&format!("file {first}"), &last, Phase::Began);
        for _ in 0..30 {
            screen.tick();
        }
        assert!(!screen.files().contains(&first), "{:?}", screen.files());
    }
}
