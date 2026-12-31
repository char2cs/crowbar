use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, Context, Div, FontWeight, Hsla, InteractiveElement as _, IntoElement as _,
    ParentElement as _, Pixels, ScrollHandle, SharedString, StatefulInteractiveElement as _,
    Styled as _, Window, canvas, div, px,
};
use ideshell::TabLook;
use ui::{
    ClickTarget as _, Icon, IconName, Palette, PartRole, PartState, Pose, ReadPart, Readable as _,
    Surface, Theme, text_size, touch_wash,
};

use crate::code_page::CodePage;
use crate::code_page::bar::Frames;
use crate::code_page::tab_bar::rounding::{CORNERS, seen_in};
use crate::look::glyph::of_tab;
use crate::look::line::tall_enough;
use crate::workspace::tab::bar_tab::BarTab;
use crate::workspace::tab::shown::Shown;

const HEIGHT: f32 = 44.0;
const PADDING: f32 = 14.0;
const GAP: f32 = 8.0;
const TEXT: f32 = 15.0;
const PICTURE: f32 = 17.0;
const CROSS: f32 = 14.0;
const CROSS_REACH: f32 = 28.0;
const MARK: f32 = 7.0;
const UNSAVED: &str = "not saved";

pub(super) struct Drawn {
    pub(super) of: BarTab,
    pub(super) pose: Pose,
    pub(super) frames: Frames,
    pub(super) scroll: ScrollHandle,
}

impl Drawn {
    pub(super) fn draw(
        self,
        window: &Window,
        cx: &Context<'_, CodePage>,
    ) -> AnyElement {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let Self {
            of,
            pose,
            frames,
            scroll,
        } = self;
        let ink = ink_of(pose, &palette);
        let is_shown = pose == Pose::On;
        let part = ReadPart::new(id_of("tab", &of.what), words_of(&of.look), PartRole::Tab);
        let chosen = is_shown.then_some(PartState::Selected);
        let look = of.look.clone();
        div()
            .id(part.id.clone())
            .relative()
            .flex()
            .flex_grow(1.0)
            .flex_shrink_0()
            .items_center()
            .justify_center()
            .gap(px(GAP))
            .h(height(window))
            .px(px(PADDING))
            .text_size(text_size::of(TEXT))
            .font_weight(FontWeight::MEDIUM)
            .text_color(ink)
            .click_target()
            .child(pill((pose, &palette), scroll))
            .child(of_tab(&look, px(PICTURE), ink))
            .child(div().whitespace_nowrap().child(look.label))
            .children(look.dirty.then(|| mark(ink)))
            .children(is_shown.then(|| cross(&of, window, cx)))
            .child(framing(&of.what, frames))
            .readable(part.in_state(chosen))
            .on_click(cx.listener(move |page, _, _, cx| show(page, &of.what, cx)))
            .into_any_element()
    }
}

pub(super) fn height(window: &Window) -> Pixels {
    tall_enough((HEIGHT, TEXT), window)
}

pub(super) fn grown(window: &Window) -> Pixels {
    height(window) - px(HEIGHT)
}

fn ink_of(
    pose: Pose,
    palette: &Palette,
) -> Hsla {
    match pose {
        Pose::On => palette.foreground(),
        Pose::Off => palette.muted_foreground(),
    }
}

fn pill(
    (pose, palette): (Pose, &Palette),
    scroll: ScrollHandle,
) -> AnyElement {
    let (card, wash) = (palette.card(), palette.accent());
    let draw = move |frame, window: &mut Window, cx: &mut App| {
        let seen = seen_in(scroll.bounds(), frame);
        let corners = px(CORNERS).min(seen.size.width / 2.0);
        let mut pill = div()
            .relative()
            .w(seen.size.width)
            .h(seen.size.height)
            .rounded(corners)
            .when(pose == Pose::On, |it| it.bg(card).shadow_sm())
            .child(touch_wash(wash, corners))
            .into_any_element();
        pill.prepaint_as_root(seen.origin, seen.size.into(), window, cx);
        pill
    };
    canvas(draw, |_, mut pill, window, cx| pill.paint(window, cx))
        .absolute()
        .inset_0()
        .into_any_element()
}

fn mark(ink: Hsla) -> Div {
    div().flex_none().size(px(MARK)).rounded_full().bg(ink)
}

fn cross(
    tab: &BarTab,
    window: &Window,
    cx: &Context<'_, CodePage>,
) -> AnyElement {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let id = id_of("close", &tab.what);
    let words = format!("Close {}", tab.look.label);
    let what = tab.what.clone();
    div()
        .id(id.clone())
        .relative()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(CROSS_REACH))
        .mr(px((CROSS - CROSS_REACH) / 2.0))
        .rounded_full()
        .click_target()
        .child(touch_wash(palette.accent(), px(CROSS_REACH / 2.0)))
        .child(Icon::new(IconName::X).size(px(CROSS)))
        .readable(ReadPart::new(id, words, PartRole::Button))
        .on_click(cx.listener(move |page, _, _, cx| {
            cx.stop_propagation();
            close(page, &what, cx);
        }))
        .into_any_element()
}

fn show(
    page: &CodePage,
    what: &Shown,
    cx: &mut Context<'_, CodePage>,
) {
    if let Shown::Tab(pane) = what {
        page.tell(cx, |workspace, cx| workspace.select(pane, cx));
    }
}

fn close(
    page: &CodePage,
    what: &Shown,
    cx: &mut Context<'_, CodePage>,
) {
    page.tell(cx, |workspace, cx| match what {
        Shown::Tab(pane) => workspace.close(pane, cx),
        Shown::NewTab => workspace.close_new_tab(cx),
    });
}

fn words_of(look: &TabLook) -> SharedString {
    if look.dirty {
        return format!("{}, {UNSAVED}", look.label).into();
    }
    look.label.clone()
}

fn id_of(
    part: &str,
    what: &Shown,
) -> SharedString {
    match what {
        Shown::Tab(pane) => format!("{part} {pane}").into(),
        Shown::NewTab => format!("{part} new").into(),
    }
}

fn framing(
    what: &Shown,
    frames: Frames,
) -> AnyElement {
    let Shown::Tab(pane) = what.clone() else {
        return gpui::Empty.into_any_element();
    };
    canvas(
        move |frame, _, _| frames.borrow_mut().push((pane, frame)),
        |_, (), _, _| {},
    )
    .absolute()
    .inset_0()
    .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn only_the_shown_tab_has_a_cross_and_a_change_is_said(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs"] {
            screen.open_file(name);
        }
        assert!(screen.is_seen("close b.rs"));
        assert!(!screen.is_seen("close a.rs"));
        screen.type_into_file("x");
        assert_eq!(screen.words_of("tab b.rs"), "b.rs, not saved");
    }

    #[gpui::test]
    fn a_tab_grows_with_the_text_and_stays_within_its_bar(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        for (scale, height) in [(1.0, 44.0), (3.0, 73.0)] {
            screen.scale_text(scale);
            let tab = screen.frame_of("tab a.rs");
            let plus = screen.frame_of("new tab");
            assert!((tab.height - height).abs() < 1.0, "at {scale}: {tab:?}");
            let middles = tab.y + tab.height / 2.0 - plus.y - plus.height / 2.0;
            assert!(middles.abs() < 1.0, "at {scale}: {tab:?} {plus:?}");
            let place = screen.place_of_code();
            assert!(place.y + place.height <= tab.y, "at {scale}: {place:?}");
        }
    }
}
