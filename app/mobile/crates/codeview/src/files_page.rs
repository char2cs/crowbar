mod carry;
mod drawing;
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
    Glide, IconName, PartRole, ReadPart, Readable as _, Surface, TextInput, TextInputEvent,
    TextInputStyle,
};
use ui::{Theme, text_size};

use crate::files_page::carry::carried::Carried;
use crate::files_page::framing::{ending, framing};
use crate::files_page::listed::Listed;
use crate::look::frame::Frames;
use crate::workspace::Workspace;
use crate::workspace::file::offering::ROOT;

const FILTER: &str = "Find a file";
const FILES: &str = "Files";
const TITLE: (f32, f32) = (30.0, 34.0);
const ROUTE: (f32, f32) = (11.5, 14.0);
const BETWEEN: f32 = 2.0;
const AROUND: (f32, f32) = (18.0, 8.0);
const PADDING: f32 = 12.0;
const MARGIN: f32 = 10.0;
const INSIDE: f32 = 13.0;

pub struct FilesPage {
    workspace: Entity<Workspace>,
    hole: AnyView,
    filter: Entity<TextInput>,
    listed: Option<Listed>,
    carried: Option<Carried>,
    scroll: ScrollHandle,
    frames: Frames,
    filter_end: Rc<Cell<Option<f32>>>,
    raised: Option<Glide>,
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
                .on(Surface::Ground)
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
            carried: None,
            scroll: ScrollHandle::new(),
            frames,
            filter_end: Rc::default(),
            raised: None,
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
        self.drop_a_stranger(cx);
        cx.notify();
    }

    fn heading(
        &self,
        title: String,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> gpui::Div {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Ground);
        let thread = self.workspace.read(cx).thread();
        let route = thread.map_or_default(|thread| thread.route.clone());
        div()
            .relative()
            .flex_none()
            .px(px(AROUND.0))
            .py(px(AROUND.1))
            .child(
                div()
                    .font_family(theme.heading_family())
                    .text_size(text_size::of(TITLE.0))
                    .line_height(text_size::of(TITLE.1))
                    .text_color(palette.foreground())
                    .child(title.clone()),
            )
            .child(
                whole_or_cut(div(), &theme)
                    .mt(px(BETWEEN))
                    .font_family(theme.mono_family())
                    .text_size(text_size::of(ROUTE.0))
                    .line_height(text_size::of(ROUTE.1))
                    .text_color(palette.muted_foreground())
                    .child(route),
            )
            .readable(ReadPart::new("files heading", title, PartRole::Heading))
    }

    fn field(
        &self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> impl IntoElement + use<> {
        let line = text_size::LINE_HEIGHT.to_pixels(window.rem_size());
        let line = line.max(TextInputStyle::Touch.height());
        let palette = Theme::of(window, cx).palette(Surface::Ground);
        let fill = palette.sidebar_element_idle();
        div()
            .relative()
            .flex()
            .flex_col()
            .justify_center()
            .flex_none()
            .min_h(line + px(PADDING))
            .px(px(MARGIN))
            .pb(px(PADDING))
            .child(
                div()
                    .flex()
                    .flex_col()
                    .justify_center()
                    .min_h(line)
                    .px(px(INSIDE))
                    .rounded_full()
                    .bg(fill)
                    .child(self.filter.clone()),
            )
            .child(ending(&self.filter_end))
            .readable(ReadPart::new("filter", FILTER, PartRole::Search))
    }
}

fn whole_or_cut(
    line: gpui::Div,
    theme: &Theme,
) -> gpui::Div {
    if theme.ui_scale() >= Theme::ACCESSIBILITY_TEXT_SCALE {
        return line;
    }
    line.truncate()
}

impl Render for FilesPage {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.follow_the_finger(window, cx);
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
        let field = self.field(window, cx);
        let heading = self.heading(FILES.to_owned(), window, cx);
        page.child(heading.child(framing(ROOT, &self.frames)))
            .child(field)
            .child(
                self.root_wash(window, cx)
                    .flex_1()
                    .min_h_0()
                    .child(self.tree(window, cx)),
            )
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Hsla, TestAppContext, rgb};
    use ui::{Appearance, SpaceLook, SpaceTint, Surface, Theme};

    use crate::test_support::screen::Screen;

    const INK: u32 = 0x00f4_f3ee;

    fn color_the_space(screen: &mut Screen<'_>) {
        screen.cx.update(|window, cx| {
            let tint = SpaceTint::of(rgb(0x0033_6699), Appearance::Dark).with_ink(rgb(INK));
            let own = window.window_handle().window_id();
            Theme::wear(own, SpaceLook::new(tint), cx);
        });
        screen.settle();
    }

    #[gpui::test]
    fn the_words_wear_the_ink_of_a_colored_space_and_the_window_s_without_one(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        let of_the_window = screen.cx.update(|window, cx| {
            let palette = Theme::of(window, cx).palette(Surface::Window);
            [palette.foreground(), palette.muted_foreground()]
        });
        for part in ["filter", "file src", "section git.changes"] {
            let inks = screen.inks_in(part);
            let own = of_the_window.map(|ink| inks.contains(&ink));
            assert!(own.contains(&true), "{part}: {inks:?}");
        }
        color_the_space(&mut screen);
        for part in ["filter", "file src", "section git.changes"] {
            let inks = screen.inks_in(part);
            let ink = Hsla::from(rgb(INK));
            let mut worn = inks.iter().map(|worn| worn.alpha(1.0));
            assert!(worn.any(|worn| worn == ink), "{part}: {inks:?}");
            let left = of_the_window.iter().any(|ink| inks.contains(ink));
            assert!(!left, "{part}: {inks:?}");
        }
    }

    #[gpui::test]
    fn the_heading_has_a_line_for_its_name_and_one_for_the_route(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        for (scale, height) in [(1.0, 66.0), (2.0, 114.0)] {
            screen.scale_text(scale);
            let heading = screen.frame_of("files heading");
            assert!(
                (heading.height - height).abs() < 0.5,
                "{scale}: {heading:?}"
            );
        }
    }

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

    #[gpui::test]
    fn the_filter_is_a_filled_field_within_the_drawer(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        let room = screen.frame_of("filter");
        let quads = screen.cx.update(|window, cx| {
            let fill = Theme::of(window, cx).palette(Surface::Ground);
            let fill = gpui::Background::from(fill.sidebar_element_idle());
            let quads = window.painted_quads().into_iter();
            let scale = window.scale_factor();
            let filled = quads.filter(move |quad| quad.background == fill);
            filled
                .map(|quad| quad.bounds.map(|side| side.0 / scale))
                .collect::<Vec<_>>()
        });
        let field = quads.iter().find(|field| field.origin.y >= room.y);
        let field = field.expect("a field");
        assert_eq!((field.origin.x, field.origin.y), (room.x + 10.0, room.y));
        let wide = (field.size.width, field.size.height);
        assert_eq!(wide, (room.width - 20.0, 44.0));
    }
}
