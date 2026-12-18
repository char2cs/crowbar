use std::sync::Arc;

use gpui::{
    BoxShadow, Context, Div, InteractiveElement as _, IntoElement, ParentElement as _, RenderImage,
    Stateful, StatefulInteractiveElement as _, Styled as _, Window, canvas, div, point, px,
};
use gradient::{Preset, pages};
use ui::{ClickTarget as _, IconName, Motion};

use crate::knob::knob_button::PickerButton;
use crate::palette::look::{CARET_SIDE, FIELD_SIDE, Look, SWATCH_SHADOW, blit, color_of};
use crate::palette::swatches::page_turn::PageTurn;
use crate::theme_picker::ThemePicker;

const SWATCH: f32 = 26.0;
const PAGE_MARGIN: f32 = 10.0;
const SHADOW_ROOM: f32 = 2.0;
const PAGE_WIDTH: f32 = FIELD_SIDE - 2.0 * (CARET_SIDE + PAGE_MARGIN);

impl ThemePicker {
    pub(crate) fn swatch_row(
        &mut self,
        look: &Look,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Div {
        let shown = (SWATCH, self.swatches.page);
        self.swatches.art.refresh(shown, (window, cx));
        let viewport = div()
            .flex_none()
            .w(px(PAGE_WIDTH))
            .mx(px(PAGE_MARGIN))
            .py(px(SHADOW_ROOM))
            .overflow_hidden()
            .child(strip(self, look, cx));
        div()
            .flex()
            .items_center()
            .child(caret(self, PageTurn::Back, cx))
            .child(viewport)
            .child(caret(self, PageTurn::Forward, cx))
    }
}

fn caret(
    picker: &ThemePicker,
    turn: PageTurn,
    cx: &mut Context<'_, ThemePicker>,
) -> PickerButton {
    let (selector, icon) = match turn {
        PageTurn::Back => ("theme-page-left", IconName::CaretLeft),
        PageTurn::Forward => ("theme-page-right", IconName::CaretRight),
    };
    let state = picker.swatches.caret_state(turn);
    PickerButton::new(selector, icon, state)
        .side(CARET_SIDE)
        .on_press(cx.listener(move |picker, _, _, cx| {
            let clock = (cx.background_executor().now(), Motion::of(cx));
            picker.swatches.turn(turn, clock);
            cx.notify();
        }))
}

fn strip(
    picker: &ThemePicker,
    look: &Look,
    cx: &mut Context<'_, ThemePicker>,
) -> Div {
    let now = cx.background_executor().now();
    let offset = picker.swatches.slide.value(now, Motion::of(cx));
    let sheets = pages().iter().enumerate().map(|(number, presets)| {
        let swatches = presets
            .iter()
            .enumerate()
            .map(|(index, preset)| swatch(picker, (number, index), (preset, look), cx));
        div()
            .flex()
            .flex_none()
            .justify_between()
            .w(px(PAGE_WIDTH))
            .px(px(1.0))
            .children(swatches)
    });
    div().flex().ml(px(-offset * PAGE_WIDTH)).children(sheets)
}

fn swatch(
    picker: &ThemePicker,
    place: (usize, usize),
    drawn: (&'static Preset, &Look),
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let ((page, index), (preset, look)) = (place, drawn);
    let number = page * pages()[0].len() + index;
    let art = picker.swatches.art.image(number);
    let flat = preset.swatch().first().filter(|_| art.is_none());
    let face = div()
        .id(("theme-swatch", number))
        .relative()
        .flex_none()
        .size(px(SWATCH))
        .rounded_full()
        .shadow(vec![hairline(look)])
        .cursor_pointer()
        .click_target()
        .debug_selector(move || format!("theme-swatch-{page}-{index}"))
        .on_click(cx.listener(move |picker, _, _, cx| {
            picker.edit(|theme| theme.field_mut().apply(preset), cx);
        }));
    let face = flat
        .into_iter()
        .fold(face, |face, &color| face.bg(color_of(color)));
    face.children(art.map(glows))
}

fn hairline(look: &Look) -> BoxShadow {
    BoxShadow {
        color: look.tone(SWATCH_SHADOW).into(),
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(1.0),
        spread_radius: ui::stroke::HAIRLINE,
        inset: false,
    }
}

fn glows(image: Arc<RenderImage>) -> impl IntoElement {
    let paint = move |bounds, (), window: &mut Window, _: &mut gpui::App| {
        blit(window, (bounds, bounds), px(SWATCH / 2.0), image);
    };
    canvas(|_, _, _| (), paint).absolute().inset_0()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gradient::SpaceTheme;

    use crate::test_support::open;

    #[gpui::test]
    fn nine_swatches_fit_between_the_carets(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let find = |editor: &mut crate::test_support::Opened<'_>, selector| {
            editor.window.debug_bounds(selector).expect(selector)
        };
        let left = find(&mut editor, "theme-page-left");
        let right = find(&mut editor, "theme-page-right");
        let first = find(&mut editor, "theme-swatch-0-0");
        let last = find(&mut editor, "theme-swatch-0-8");
        assert!(first.left() > left.right(), "{first:?} {left:?}");
        assert!(last.right() < right.left(), "{last:?} {right:?}");
        assert!(
            (f32::from(first.size.width) - 26.0).abs() < 0.5,
            "{first:?}"
        );
    }
}
