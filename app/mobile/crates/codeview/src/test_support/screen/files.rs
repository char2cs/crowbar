use std::time::Duration;

use gpui::{Hsla, Pixels, Point, point, px};
use sheet::{Answer, HeldRow};
use stage::Page;
use ui::Motion;

use crate::test_support::screen::Screen;

const TICK: Duration = Duration::from_millis(1);

impl Screen<'_> {
    pub(crate) fn let_pass(
        &mut self,
        span: Duration,
    ) {
        self.cx.executor().advance_clock(span);
        self.settle();
    }

    pub(crate) fn reduce_motion(&mut self) {
        self.cx.update(|_, cx| cx.set_global(Motion::reduced()));
    }

    pub(crate) fn tick(&mut self) {
        self.let_pass(TICK);
    }

    pub(crate) fn drawn_at(
        &mut self,
        selector: &'static str,
    ) -> (f32, f32) {
        let frame = self.cx.debug_bounds(selector).expect("it is drawn");
        (frame.left().into(), frame.right().into())
    }

    pub(crate) fn inks_in(
        &mut self,
        id: &str,
    ) -> Vec<Hsla> {
        let frame = self.part(id).frame;
        self.cx.update(|window, _| {
            let frame = frame.scale(window.scale_factor());
            let sprites = window.rendered_scene().monochrome_sprites.iter();
            let inside = sprites.filter(|sprite| frame.contains(&sprite.bounds.center()));
            inside.map(|sprite| sprite.color).collect()
        })
    }
    pub(crate) fn files(&mut self) -> Vec<String> {
        let parts = self.parts();
        let rows = parts
            .iter()
            .filter_map(|part| part.id.strip_prefix("file "));
        rows.map(str::to_owned).collect()
    }

    pub(crate) fn scroll_files(
        &mut self,
        by: f32,
    ) {
        self.scroll(point(px(200.0), px(500.0)), (0.0, by));
    }

    pub(crate) fn tap_the_status_bar(
        &mut self,
        page: Page,
    ) {
        if page == Page::Files {
            let files = self
                .stand
                .read_with(self.cx, |stand, _| stand.files.clone());
            files.update_in(self.cx, |files, window, cx| files.scroll_to_top(window, cx));
            self.settle();
            return self.come_to_rest();
        }
        self.workspace
            .update(self.cx, |workspace, cx| workspace.scroll_to_top(page, cx));
        self.settle();
    }

    pub(crate) fn row_in_files(
        &mut self,
        at: Point<Pixels>,
    ) -> Option<HeldRow> {
        let files = self
            .stand
            .read_with(self.cx, |stand, _| stand.files.clone());
        files.read_with(self.cx, |files, cx| files.row_at(at, cx))
    }

    pub(crate) fn held_in_files(
        &mut self,
        id: &str,
    ) -> Option<HeldRow> {
        let at = self.middle_of(id);
        self.row_in_files(at)
    }

    pub(crate) fn offered_on(
        &mut self,
        id: &str,
    ) -> Vec<String> {
        let held = self.held_in_files(id).expect("a row can be held");
        let titled = held.groups.iter().map(|group| {
            let entries = group.entries.iter().map(|entry| entry.title.clone());
            entries.collect::<Vec<_>>()
        });
        titled.collect::<Vec<_>>().join(&"|".to_owned())
    }

    pub(crate) fn pick_on(
        &mut self,
        id: &str,
        title: &str,
    ) {
        let held = self.held_in_files(id).expect("a row can be held");
        let mut entries = held.groups.iter().flat_map(|group| &group.entries);
        let entry = entries.find(|entry| entry.title == title);
        let entry = entry.expect("it is offered").id.clone();
        self.answer(&Answer::PickEntry {
            menu: held.id,
            entry,
        });
    }
}
