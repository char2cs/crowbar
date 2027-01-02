mod cross;
mod portion;

use std::time::Instant;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, Context, Div, FontWeight, Hsla, InteractiveElement as _, IntoElement as _,
    ParentElement as _, Pixels, ScrollHandle, SharedString, Stateful,
    StatefulInteractiveElement as _, Styled as _, Window, canvas, div, px,
};
use ideshell::TabLook;
use ui::{
    ClickTarget as _, Palette, PartRole, PartState, Pose, ReadPart, Readable as _, Surface, Theme,
    text_size, touch_wash,
};

use crate::code_page::CodePage;
use crate::code_page::bar::Frames;
use crate::code_page::bar::standing::Standing;
use crate::code_page::tab_bar::drawn::cross::{cross, cross_look};
use crate::code_page::tab_bar::drawn::portion::Portion;
use crate::code_page::tab_bar::rounding::{CORNERS, seen_in};
use crate::look::glyph::of_tab;
use crate::look::line::tall_enough;
use crate::workspace::tab::shown::Shown;

const HEIGHT: f32 = 44.0;
const PADDING: f32 = 14.0;
const GAP: f32 = 8.0;
const TEXT: f32 = 15.0;
const PICTURE: f32 = 17.0;
const MARK: f32 = 7.0;
const UNSAVED: &str = "not saved";

pub(super) struct Drawn<'held> {
    pub(super) held: &'held Standing,
    pub(super) now: Instant,
    pub(super) frames: Frames,
    pub(super) scroll: ScrollHandle,
}

impl Drawn<'_> {
    pub(super) fn draw(
        self,
        window: &Window,
        cx: &Context<'_, CodePage>,
    ) -> AnyElement {
        let (held, now) = (self.held, self.now);
        let whole = self.whole(window, cx);
        if !held.is_changing(now) {
            return whole.into_any_element();
        }
        let share = held.share(now);
        let whole = whole.w_full().into_any_element();
        Portion { share, whole }.into_any_element()
    }

    fn whole(
        self,
        window: &Window,
        cx: &Context<'_, CodePage>,
    ) -> Stateful<Div> {
        let of = self.held.tab.clone();
        let is_shown = self.held.pose == Pose::On;
        let face = self.face(window, cx);
        if self.held.is_leaving() {
            return face.children(is_shown.then(cross_look));
        }
        let part = ReadPart::new(id_of("tab", &of.what), words_of(&of.look), PartRole::Tab);
        let chosen = is_shown.then_some(PartState::Selected);
        face.click_target()
            .children(is_shown.then(|| cross((id_of("close", &of.what), &of), window, cx)))
            .child(framing(&of.what, self.frames))
            .readable(part.in_state(chosen))
            .on_click(cx.listener(move |page, _, _, cx| show(page, &of.what, cx)))
    }

    fn face(
        &self,
        window: &Window,
        cx: &App,
    ) -> Stateful<Div> {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let (pose, tab) = (self.held.pose, &self.held.tab);
        let ink = ink_of(pose, &palette);
        div()
            .id(id_of("tab", &tab.what))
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
            .child(pill((pose, &palette), self.scroll.clone()))
            .child(of_tab(&tab.look, px(PICTURE), ink))
            .child(div().whitespace_nowrap().child(tab.look.label.clone()))
            .children(tab.look.dirty.then(|| mark(ink)))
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

fn show(
    page: &CodePage,
    what: &Shown,
    cx: &mut Context<'_, CodePage>,
) {
    if let Shown::Tab(pane) = what {
        page.tell(cx, |workspace, cx| workspace.select(pane, cx));
    }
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
    fn a_change_is_said(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("b.rs");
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
