use gpui::prelude::FluentBuilder as _;
use gpui::{
    Context, Div, InteractiveElement as _, ParentElement as _, Pixels, SharedString, Stateful,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ideshell::tone_color;
use slotview::Segment;
use stage::Page;
use ui::{
    ClickTarget as _, FittedText, Palette, PartRole, ReadPart, Readable as _, Theme, touch_wash,
};

use crate::page::drawing::ground::surface_of;
use crate::page::header::words::Words;
use crate::page::part::part;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;

const NAME: (f32, f32) = (22.0, 25.0);
const PLACE: (f32, f32) = (11.5, 14.0);
const BETWEEN: f32 = 6.0;
const CORNERS: f32 = 10.0;

pub(super) fn words(
    shown: (Page, &Words, Pixels),
    window: &Window,
    cx: &Context<'_, StageView>,
) -> Stateful<Div> {
    let (page, said, least) = shown;
    let theme = Theme::of(window, cx);
    let palette = theme.palette(surface_of(page));
    let scale = theme.ui_scale();
    let id = part("title", page);
    let selector = id.clone();
    let place = line(PLACE, scale)
        .flex()
        .gap(px(BETWEEN * scale))
        .font_family(theme.mono_family())
        .children(
            said.place
                .iter()
                .map(|segment| piece(segment, &palette, scale)),
        );
    let title = div()
        .id(id.clone())
        .debug_selector(move || selector.to_string())
        .relative()
        .flex()
        .flex_col()
        .justify_center()
        .h(least)
        .when(said.opens.is_some(), |title| {
            title.child(touch_wash(palette.accent(), px(CORNERS)))
        })
        .child(name(said, least, scale).font_family(theme.heading_family()))
        .when(!said.place.is_empty(), |title| title.child(place));
    let below = told_of(&said.place);
    let Some(opens) = &said.opens else {
        let part = ReadPart::new(id, said.name.clone(), PartRole::Heading);
        return title.readable(part.valued(below));
    };
    let label = SharedString::from(format!("{}, {opens}", said.name));
    title
        .click_target()
        .readable(ReadPart::new(id, label, PartRole::Button).valued(below))
        .on_click(cx.listener(move |_, _, _, cx| cx.emit(StageEvent::Title(page))))
}

fn line(
    (size, height): (f32, f32),
    scale: f32,
) -> Div {
    let line = div().min_w_0().text_size(px(size * scale));
    line.line_height(px(height * scale))
}

fn name(
    said: &Words,
    least: Pixels,
    scale: f32,
) -> Div {
    let below = said.place.first().map_or(0.0, |_| PLACE.1);
    let room = f32::from(least) - below * scale;
    FittedText::line(said.name.clone(), NAME, (room, scale))
}

fn told_of(place: &[Segment]) -> Option<String> {
    let texts: Vec<&str> = place.iter().map(|segment| segment.text.as_str()).collect();
    (!texts.is_empty()).then(|| texts.join(" "))
}

fn piece(
    segment: &Segment,
    palette: &Palette,
    scale: f32,
) -> Div {
    let color = tone_color(segment.tone, palette);
    if segment.tone == slotview::Tone::Muted {
        let text = segment.text.clone();
        return FittedText::line(text, PLACE, (PLACE.1 * scale, scale)).text_color(color);
    }
    div()
        .flex_none()
        .text_color(color)
        .child(segment.text.clone())
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use slotview::Tone;
    use ui::Readout;

    use super::*;
    use crate::page::filling::Filling;
    use crate::page::header::Header;
    use crate::page::header::title::Title;
    use crate::test_support::opened::{Opened, open};

    fn shown(
        cx: &mut TestAppContext,
        opens: Option<&'static str>,
    ) -> Opened {
        let place = |text: &str, tone: Tone| Segment {
            text: text.to_owned(),
            tone,
            mono: false,
        };
        let title = Title::Words(Words {
            name: "Round the total".into(),
            place: vec![
                place("shop/round", Tone::Muted),
                place("+34", Tone::Positive),
            ],
            opens: opens.map(SharedString::from),
        });
        let header = Header {
            title,
            buttons: Vec::new(),
        };
        let filling = Filling {
            header: Some(header),
            ..Filling::default()
        };
        let mut opened = open(cx, (Page::Thread, px(402.0)));
        opened.change(|view, _, cx| view.fill(Page::Thread, filling, cx));
        opened
    }

    fn told(opened: &mut Opened) -> (PartRole, String) {
        let parts = opened.window.update(Readout::of);
        let found = parts.iter().find(|part| part.id == "title-thread");
        let found = found.expect("the title");
        (found.role, found.label.to_string())
    }

    #[gpui::test]
    fn a_name_says_what_it_opens_and_is_pressed_only_then(cx: &mut TestAppContext) {
        let mut plain = shown(cx, None);
        plain.press("title-thread");
        assert_eq!(plain.heard(), []);
        let want = (PartRole::Heading, "Round the total".to_owned());
        assert_eq!(told(&mut plain), want);
        let mut opens = shown(cx, Some("review changes"));
        opens.press("title-thread");
        assert_eq!(opens.heard(), [StageEvent::Title(Page::Thread)]);
        let want = (
            PartRole::Button,
            "Round the total, review changes".to_owned(),
        );
        assert_eq!(told(&mut opens), want);
    }

    #[gpui::test]
    fn a_name_and_its_place_are_fitted_into_the_bar_at_every_accessibility_size(
        cx: &mut TestAppContext
    ) {
        let mut opened = shown(cx, None);
        for size in [28.0, 33.0, 40.0, 47.0, 53.0] {
            opened.change(|_, _, cx| Theme::app(cx).with_text_scale(size / 17.0).install(cx));
            let drawn = [
                "title-thread",
                "fitted Round the total",
                "fitted shop/round",
            ];
            let [bar, name, place] = drawn.map(|part| opened.bounds(part));
            assert_eq!(name.intersect(&bar), name, "{size}");
            assert_eq!(place.intersect(&bar), place, "{size}");
        }
    }
}
