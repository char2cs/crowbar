mod drawing;
mod entry;
mod framing;
mod holding;
mod listed;
mod switch;
mod tree;

use std::cell::Cell;
use std::rc::Rc;

use gpui::{
    AnyView, AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render,
    ScrollHandle, Styled as _, Subscription, Window, div, px,
};
use ui::{
    IconName, PartRole, ReadPart, Readable as _, Surface, TextInput, TextInputEvent, TextInputStyle,
};
use ui::{Theme, text_size};

use crate::files_page::framing::{ending, framing};
use crate::files_page::listed::Listed;
use crate::look::frame::Frames;
use crate::workspace::Workspace;
use crate::workspace::file::offering::ROOT;

const FILTER: &str = "Find a file";
const FILES: &str = "Files";
const TITLE: f32 = 22.0;
const ROUTE: f32 = 12.0;
const PADDING: f32 = 12.0;

pub struct FilesPage {
    workspace: Entity<Workspace>,
    hole: AnyView,
    filter: Entity<TextInput>,
    listed: Option<Listed>,
    scroll: ScrollHandle,
    frames: Frames,
    filter_end: Rc<Cell<Option<f32>>>,
    _heard: [Subscription; 2],
}

ui::opaque_debug!(FilesPage);

impl FilesPage {
    pub fn new(
        workspace: Entity<Workspace>,
        hole: AnyView,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let filter = cx.new(|cx| {
            TextInput::new(FILTER, cx)
                .on(Surface::Window)
                .style(TextInputStyle::Touch)
                .leading_icon(IconName::MagnifyingGlass)
        });
        let heard = [
            cx.observe(&workspace, |this, _, cx| this.follow(cx)),
            cx.subscribe(&filter, |this, _, _: &TextInputEvent, cx| this.follow(cx)),
        ];
        let frames = Rc::clone(&workspace.read(cx).rows);
        Self {
            workspace,
            hole,
            filter,
            listed: None,
            scroll: ScrollHandle::new(),
            frames,
            filter_end: Rc::default(),
            _heard: heard,
        }
    }

    #[must_use]
    pub fn filter_ends_at(&self) -> Option<f32> {
        self.filter_end.get()
    }

    fn tell(
        &self,
        cx: &mut Context<'_, Self>,
        act: impl FnOnce(&mut Workspace, &mut Context<'_, Workspace>),
    ) {
        self.workspace.update(cx, act);
    }

    fn follow(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.forget_unstamped();
        cx.notify();
    }

    fn heading(
        &self,
        title: String,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> gpui::Div {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let thread = self.workspace.read(cx).thread();
        let route = thread.map_or_default(|thread| thread.route.clone());
        div()
            .relative()
            .flex_none()
            .px(px(PADDING))
            .pb(px(PADDING / 2.0))
            .child(
                div()
                    .font_family(theme.heading_family())
                    .text_size(text_size::of(TITLE))
                    .text_color(palette.foreground())
                    .child(title.clone()),
            )
            .child(
                div()
                    .truncate()
                    .font_family(theme.mono_family())
                    .text_size(text_size::of(ROUTE))
                    .text_color(palette.muted_foreground())
                    .child(route),
            )
            .readable(ReadPart::new("files heading", title, PartRole::Heading))
    }
}

impl Render for FilesPage {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.frames.borrow_mut().clear();
        self.filter_end.set(None);
        let page = div().flex().flex_col().size_full();
        let page = page.children(self.switch(window, cx));
        if let Some(shown) = self.workspace.read(cx).shown_panel() {
            let place = self.hole.clone();
            return page
                .child(self.heading(shown.title, window, cx))
                .child(div().relative().flex_1().min_h_0().child(place));
        }
        let line = text_size::LINE_HEIGHT.to_pixels(window.rem_size());
        let line = line.max(TextInputStyle::Touch.height());
        let field = div()
            .relative()
            .flex()
            .flex_col()
            .justify_center()
            .flex_none()
            .min_h(line + px(PADDING))
            .px(px(PADDING))
            .pb(px(PADDING))
            .child(self.filter.clone())
            .child(ending(&self.filter_end))
            .readable(ReadPart::new("filter", FILTER, PartRole::Search));
        let heading = self.heading(FILES.to_owned(), window, cx);
        page.child(heading.child(framing(ROOT, &self.frames)))
            .child(field)
            .child(div().flex_1().min_h_0().child(self.tree(window, cx)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_file_opens_a_tab_and_leads_back_to_the_code(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("README.md", "# hello");
        screen.turn_to_files();
        screen.press("file README.md");
        assert_eq!(screen.turned(), Some(stage::Page::Code));
        screen.turn_to_code();
        assert_eq!(screen.tabs(), ["README.md"]);
    }

    #[gpui::test]
    fn the_filter_keeps_what_matches_and_its_folders(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        screen.press("filter");
        screen.keys("l i b");
        assert_eq!(screen.files(), ["src", "src/lib.rs"]);
        screen.keys("x");
        assert_eq!(screen.files(), [] as [String; 0]);
        assert_eq!(screen.words_of("files message"), "No matching files");
    }

    #[gpui::test]
    fn the_filter_holds_the_line_that_is_typed(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        for (scale, height) in [(1.0, 56.0), (3.0, 72.0)] {
            screen.scale_text(scale);
            let filter = screen.frame_of("filter");
            assert!(
                (filter.height - height).abs() < 0.5,
                "at {scale}: {filter:?}"
            );
        }
    }
}
