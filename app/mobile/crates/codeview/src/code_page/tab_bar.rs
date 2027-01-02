mod centring;
mod drawn;
mod fading;
pub(super) mod rounding;

use std::rc::Rc;
use std::time::Instant;

use gpui::{
    AnyElement, App, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Pixels, Stateful, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{
    ClickTarget as _, Icon, IconName, Motion, PartRole, Pose, ReadPart, Readable as _, Surface,
    Theme, touch_wash,
};

use crate::code_page::CodePage;
use crate::code_page::tab_bar::drawn::Drawn;
use crate::code_page::tab_bar::fading::{CORNERS, color_of, fades};
use crate::code_page::tab_bar::rounding::PADDING;
use crate::workspace::Workspace;

const HEIGHT: f32 = 52.0;
const MARGIN: (f32, f32, f32) = (8.0, 12.0, 6.0);
const SHADE_ROOM: f32 = 6.0;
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
        let now = cx.background_executor().now();
        self.stand((now, Motion::of(cx)), window, cx);
        self.bar.frames.borrow_mut().clear();
        let standing = self.bar.row.standing().iter();
        let tabs = standing.map(|held| Drawn {
            held,
            now,
            frames: Rc::clone(&self.bar.frames),
            scroll: self.bar.scroll.clone(),
        });
        let row = div()
            .id(NAME)
            .flex()
            .absolute()
            .left_0()
            .right_0()
            .top(px(-SHADE_ROOM))
            .bottom(px(-SHADE_ROOM))
            .py(px(PADDING + SHADE_ROOM))
            .pl(px(PADDING))
            .overflow_x_scroll()
            .track_scroll(&self.bar.scroll)
            .children(tabs.map(|tab| tab.draw(window, cx)));
        let bar = color_of(&Theme::of(window, cx));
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

    fn stand(
        &mut self,
        (now, motion): (Instant, Motion),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (of, tabs, shown) = self.workspace.update(cx, |workspace, cx| {
            (workspace.chat(), workspace.tabs(cx), workspace.shown())
        });
        let count = tabs.len();
        let tabs = tabs.into_iter().map(|tab| {
            let pose = Pose::from(tab.what == shown);
            (tab, pose)
        });
        self.bar.row.follow((of, tabs.collect()), now, motion);
        self.centre((&shown, count), window, cx);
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
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use ui::testing::shadow_cuts;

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

    fn casts_whole_shadows(screen: &mut Screen<'_>) -> bool {
        let cuts = screen.cx.update(|window, _| shadow_cuts(window));
        !cuts.is_empty() && cuts.iter().all(|cut| *cut == px(0.0))
    }

    #[gpui::test]
    fn the_shadow_of_the_shown_tab_runs_out(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.come_to_rest();
        assert!(casts_whole_shadows(&mut screen), "at rest");
        screen.documents.holding("b.rs", "saved");
        screen.begin_to_open("b.rs");
        screen.let_pass(Duration::from_millis(150));
        assert!(casts_whole_shadows(&mut screen), "while it grows in");
    }

    fn end_of(
        screen: &mut Screen<'_>,
        name: &str,
    ) -> f32 {
        let tab = screen.frame_of(&format!("tab {name}"));
        tab.x + tab.width
    }

    #[gpui::test]
    fn a_tab_that_opens_grows_in_beside_its_neighbor(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.come_to_rest();
        let alone = end_of(&mut screen, "a.rs");
        screen.documents.holding("b.rs", "saved");
        screen.begin_to_open("b.rs");
        let first = end_of(&mut screen, "a.rs");
        screen.let_pass(Duration::from_millis(150));
        let second = end_of(&mut screen, "a.rs");
        screen.let_pass(Duration::from_millis(150));
        let last = end_of(&mut screen, "a.rs");
        screen.come_to_rest();
        assert!(alone - first < 40.0, "{first} of {alone}");
        assert!(
            first > second + 20.0 && second > last + 20.0,
            "{first} {second} {last}"
        );
        assert!((last - end_of(&mut screen, "a.rs")).abs() < 0.5);
    }

    #[gpui::test]
    fn a_tab_that_closes_shrinks_and_is_no_longer_there_for_a_finger(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs"] {
            screen.open_file(name);
        }
        screen.come_to_rest();
        let before = end_of(&mut screen, "a.rs");
        screen.press("close b.rs");
        let first = end_of(&mut screen, "a.rs");
        assert!(!screen.is_seen("tab b.rs") && !screen.is_seen("close b.rs"));
        screen.let_pass(Duration::from_millis(120));
        let second = end_of(&mut screen, "a.rs");
        screen.let_pass(Duration::from_millis(120));
        let last = end_of(&mut screen, "a.rs");
        screen.come_to_rest();
        assert!(first - before < 40.0, "{first} of {before}");
        assert!(first + 20.0 < second && second + 20.0 < last);
        assert!((last - end_of(&mut screen, "a.rs")).abs() < 0.5);
    }

    #[gpui::test]
    fn tabs_of_another_thread_and_with_reduced_motion_stand_at_once(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs"] {
            screen.open_file(name);
        }
        screen.come_to_rest();
        let rest = end_of(&mut screen, "a.rs");
        screen.show_thread("t2");
        screen.show_thread("t1");
        assert!((end_of(&mut screen, "a.rs") - rest).abs() < 0.5);
        screen.reduce_motion();
        screen.documents.holding("c.rs", "saved");
        screen.begin_to_open("c.rs");
        let opened = end_of(&mut screen, "a.rs");
        screen.come_to_rest();
        assert!((end_of(&mut screen, "a.rs") - opened).abs() < 0.5);
        screen.press("close c.rs");
        let closed = end_of(&mut screen, "a.rs");
        screen.come_to_rest();
        assert!((end_of(&mut screen, "a.rs") - closed).abs() < 0.5);
    }

    fn pass_frames(screen: &mut Screen<'_>) {
        for _ in 0..40 {
            screen.let_pass(Duration::from_millis(16));
        }
    }

    #[gpui::test]
    fn a_tab_that_grows_in_past_the_edge_ends_in_sight(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for nth in 0..7 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        screen.come_to_rest();
        for name in ["last.rs", "a-name-that-needs-room.rs"] {
            screen.documents.holding(name, "saved");
            screen.begin_to_open(name);
            pass_frames(&mut screen);
            let tab = screen.frame_of(&format!("tab {name}"));
            let plus = screen.frame_of("new tab").x;
            assert!((tab.x + tab.width - plus).abs() < 12.0, "{tab:?} of {plus}");
        }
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
