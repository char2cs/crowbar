use gpui::{point, px};

use crate::test_support::screen::Screen;

impl Screen<'_> {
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
}
