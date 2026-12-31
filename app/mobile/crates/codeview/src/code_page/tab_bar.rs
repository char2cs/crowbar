mod centring;
mod drawn;
mod fading;
pub(super) mod rounding;

use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Pixels, Stateful, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{
    ClickTarget as _, Icon, IconName, PartRole, Pose, ReadPart, Readable as _, Surface, Theme,
    touch_wash,
};

use crate::code_page::CodePage;
use crate::code_page::tab_bar::drawn::Drawn;
use crate::code_page::tab_bar::fading::{CORNERS, color_of, fades};
use crate::code_page::tab_bar::rounding::PADDING;
use crate::workspace::Workspace;

const HEIGHT: f32 = 52.0;
const MARGIN: (f32, f32, f32) = (8.0, 12.0, 6.0);
const REACH: f32 = 44.0;
const PLUS: f32 = 20.0;
const NAME: &str = "Open files";
const NEW: &str = "New tab";

fn height(window: &Window) -> Pixels {
    px(HEIGHT) + drawn::grown(window)
}

impl CodePage {
    #[must_use]
    pub fn room_of_the_tabs(window: &Window) -> Pixels {
        let (above, _, below) = MARGIN;
        px(above) + height(window) + px(below)
    }

    pub(super) fn tab_bar(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let (tabs, shown) = self
            .workspace
            .update(cx, |workspace, cx| (workspace.tabs(cx), workspace.shown()));
        self.centre((&shown, tabs.len()), window, cx);
        self.bar.frames.borrow_mut().clear();
        let tabs = tabs.into_iter().map(|tab| Drawn {
            pose: Pose::from(tab.what == shown),
            frames: Rc::clone(&self.bar.frames),
            scroll: self.bar.scroll.clone(),
            of: tab,
        });
        let row = div()
            .id(NAME)
            .flex()
            .size_full()
            .p(px(PADDING))
            .pr_0()
            .rounded(px(CORNERS))
            .overflow_x_scroll()
            .track_scroll(&self.bar.scroll)
            .children(tabs.map(|tab| tab.draw(window, cx)));
        let bar = color_of(&Theme::of(window, cx).palette(Surface::Window));
        let tabs = div()
            .relative()
            .flex_1()
            .min_w_0()
            .h_full()
            .child(row)
            .child(fades(&self.bar.scroll, bar));
        framed(window, cx)
            .child(tabs)
            .child(plus(window, cx))
            .into_any_element()
    }
}

fn plus(
    window: &Window,
    cx: &Context<'_, CodePage>,
) -> Stateful<Div> {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    div()
        .id(NEW)
        .relative()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(REACH))
        .mx(px(PADDING / 2.0))
        .rounded_full()
        .click_target()
        .child(touch_wash(palette.accent(), px(REACH / 2.0)))
        .child(Icon::new(IconName::Plus).size(px(PLUS)))
        .text_color(palette.foreground())
        .readable(ReadPart::new(NEW, NEW, PartRole::Button))
        .on_click(cx.listener(|page, _, _, cx| page.tell(cx, Workspace::show_new_tab)))
}

fn framed(
    window: &Window,
    cx: &App,
) -> Div {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let (above, beside, below) = MARGIN;
    div()
        .flex()
        .flex_none()
        .items_center()
        .h(height(window))
        .mt(px(above))
        .mx(px(beside))
        .mb(px(below))
        .rounded(px(CORNERS))
        .bg(palette.sidebar_element_idle())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::{MARGIN, PADDING};
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn tabs_share_the_width_and_scroll_when_they_do_not_fit(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        let alone = screen.frame_of("tab a.rs");
        screen.open_file("b.rs");
        let (first, second) = (screen.frame_of("tab a.rs"), screen.frame_of("tab b.rs"));
        assert!(alone.width > 300.0, "{alone:?}");
        assert!((first.width + second.width - alone.width).abs() < 2.0);
        for nth in 0..8 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        screen.come_to_rest();
        let last = screen.frame_of("tab file-7.rs");
        assert!(
            last.width > 60.0 && last.x + last.width <= 402.0,
            "{last:?}"
        );
        assert!(!screen.is_seen("tab a.rs"), "the first is scrolled away");
    }

    #[gpui::test]
    fn the_shown_tab_is_round_where_the_bar_cuts_it(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for nth in 0..9 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        screen.show_tab("file-4.rs");
        screen.come_to_rest();
        let bar = screen.frame_of("new tab").x - PADDING / 2.0;
        for by in [-180.0, 360.0] {
            screen.scroll_tabs(by);
            let ends = screen.ends_of_the_pill();
            let (left, right) = ends.expect("a part of it is seen");
            assert!(left >= MARGIN.1 + PADDING - 0.5, "{by}: {left}");
            assert!(right <= bar + 0.5, "{by}: {right} of {bar}");
        }
    }
}
