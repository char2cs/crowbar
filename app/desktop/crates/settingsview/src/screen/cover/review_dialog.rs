use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, Div, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _,
    Pixels, Styled as _, Window, div, px,
};
use settings::{ReviewItem, ReviewSection, Tone};
use ui::{Button, ButtonVariant, Dialog, Float, Portal, ScaledText, Surface, Theme, text_size};

use crate::frame::spacing;
use crate::interaction::Intent;
use crate::interaction::ShownReview;
use crate::interaction::Sink;
use crate::screen::cover::sheet::Sheet;
use crate::screen::pages::records::{note_text, tone_ink, written};

const CHANGED: &str = "This changed while you had it open. Check it again.";
const NOT_NOW: &str = "Not now";
const HEADING_TOP: Pixels = px(16.0);
const HEADING_FOOT: Pixels = px(4.0);
const ITEM_ENDS: Pixels = px(3.0);
const ITEM: gpui::Rems = text_size::of(13.0);
const ITEM_LINE: gpui::Rems = text_size::of(18.0);
const TEXT_LEADING: f32 = 1.45;

pub(crate) struct ReviewDialog {
    shown: ShownReview,
    sink: Sink,
}

impl ReviewDialog {
    pub(crate) fn new(
        shown: ShownReview,
        sink: Sink,
    ) -> Self {
        Self { shown, sink }
    }

    pub(crate) fn over_the_window(self) -> impl IntoElement {
        Portal::window("settings-review", move |window, cx| self.dialog(window, cx))
            .float(Float::Modal)
    }

    fn dialog(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) -> Dialog {
        let theme = Theme::of(window, cx);
        let review = &self.shown.review;
        let identity = review.identity().into_iter();
        let identity = identity.map(|line| note_text(&line, window, cx).into_any_element());
        let sections = review.sections().into_iter();
        let sections = sections.map(|section| section_view(&section, &theme));
        let sheet = Sheet {
            name: "review",
            title: review.question(),
            lead: self.shown.has_changed().then(|| changed(&theme)),
            content: identity.chain(sections).collect(),
            footer: self.footer(),
        };
        sheet.dialog(&self.sink, (window, cx))
    }

    fn footer(&self) -> Div {
        let ShownReview { review, revision } = &self.shown;
        let seen = Intent::AcceptReview(review.clone());
        let not_now = Button::new("settings-review-not-now", NOT_NOW)
            .variant(ButtonVariant::Ghost)
            .on_click(self.sink.send(Intent::CloseDialog));
        let go = Button::new(("settings-review-go", *revision), review.go())
            .on_click(self.sink.send(seen));
        let place = |name: &'static str| div().debug_selector(move || name.to_owned());
        div()
            .flex()
            .gap(spacing::COMFORTABLE)
            .child(place("review-not-now").child(not_now))
            .child(place("review-go").child(go))
    }
}

fn changed(theme: &Theme) -> AnyElement {
    div()
        .debug_selector(|| "review-changed".to_owned())
        .font_family(theme.ui_family())
        .text_size(ScaledText::Sm.size(theme))
        .text_color(tone_ink(Tone::Warning, theme))
        .child(CHANGED)
        .into_any_element()
}

fn section_view(
    section: &ReviewSection,
    theme: &Theme,
) -> AnyElement {
    let selector = format!("review-section-{}", section.heading);
    let heading = div()
        .debug_selector(move || selector)
        .pb(HEADING_FOOT)
        .text_size(ScaledText::Sm.size(theme))
        .font_weight(FontWeight::MEDIUM)
        .text_color(theme.palette(Surface::Window).muted_foreground())
        .child(section.heading);
    div()
        .pt(HEADING_TOP)
        .font_family(theme.ui_family())
        .child(heading)
        .children(section.items.iter().map(|item| item_view(item, theme)))
        .into_any_element()
}

fn item_view(
    item: &ReviewItem,
    theme: &Theme,
) -> Div {
    let palette = theme.palette(Surface::Window);
    let selector = format!("review-item-{}", item.title.text());
    let text = item.text.as_deref().map(|text| {
        div()
            .text_size(ScaledText::Sm.size(theme))
            .line_height(gpui::relative(TEXT_LEADING))
            .text_color(palette.muted_foreground())
            .child(text.to_owned())
    });
    let title = div()
        .text_size(ITEM)
        .line_height(ITEM_LINE)
        .text_color(palette.foreground())
        .when(item.title.is_mono(), |title| {
            title
                .font_family(theme.mono_family())
                .text_size(ScaledText::Sm.size(theme))
        })
        .child(written(&item.title, theme));
    div()
        .debug_selector(move || selector)
        .py(ITEM_ENDS)
        .child(title)
        .children(text)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::Line;

    use super::*;
    use crate::test_support::measure;

    fn height(
        cx: &mut TestAppContext,
        (title, text): (&str, Option<&str>),
    ) -> Pixels {
        let item = ReviewItem {
            title: Line::plain(title),
            text: text.map(str::to_owned),
        };
        let bounds = measure(cx, move |window, cx| {
            let item = item_view(&item, &Theme::of(window, cx));
            div().w(px(200.0)).child(item)
        });
        bounds.size.height
    }

    #[gpui::test]
    fn an_item_is_one_line_with_its_text_under_it_and_nothing_long_is_cut(cx: &mut TestAppContext) {
        let line = height(cx, ("A tab", None));
        assert_eq!(line, px(18.0 + 6.0));
        assert!(height(cx, ("A tab", Some("Said."))) > line);
        let long = "rm -rf build && make clean && make all && make install && make test";
        assert!(height(cx, (long, None)) > line);
    }
}
