use std::rc::Rc;

use gpui::{
    App, Div, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _, Pixels,
    RenderOnce, SharedString, Stateful, StatefulInteractiveElement as _, Styled as _, Window, div,
    px,
};

use crate::display::stage_panel::stage_shadow::header_shadow;
use crate::foundation::{Icon, IconName, Palette, Surface, Theme};

const CORNER: Pixels = px(20.0);
const TOP: Pixels = px(52.0);
const SIDE: Pixels = px(56.0);
const BOTTOM: Pixels = px(24.0);
const TITLE_SIZE: Pixels = px(38.0);
const TITLE_LINE: Pixels = px(41.8);
const PARAGRAPH_SIZE: Pixels = px(13.5);
const PARAGRAPH_LINE: Pixels = px(20.925);
const PARAGRAPH_WIDTH: Pixels = px(460.0);
const PARAGRAPH_GAP: Pixels = px(10.0);
const BACK_LEFT: Pixels = px(22.0);
const BACK_TOP: Pixels = px(18.0);
const BACK_HEIGHT: Pixels = px(24.0);
const BACK_GAP: Pixels = px(4.0);
const BACK_SIZE: Pixels = px(13.0);

type Back = Rc<dyn Fn(&mut Window, &mut App)>;

#[derive(IntoElement)]
pub(super) struct StageHeader {
    pub(super) title: SharedString,
    pub(super) paragraphs: Vec<SharedString>,
    pub(super) back: Option<Back>,
}

impl StageHeader {
    pub(super) fn new(title: SharedString) -> Self {
        Self {
            title,
            paragraphs: Vec::new(),
            back: None,
        }
    }
}

fn paragraph(
    text: SharedString,
    palette: &Palette,
) -> Div {
    div()
        .mt(PARAGRAPH_GAP)
        .max_w(PARAGRAPH_WIDTH)
        .text_size(PARAGRAPH_SIZE)
        .line_height(PARAGRAPH_LINE)
        .text_center()
        .text_color(palette.muted_foreground())
        .child(text)
}

fn back_button(
    back: Back,
    palette: &Palette,
) -> Stateful<Div> {
    let caret = Icon::new(IconName::CaretLeft).color(palette.primary());
    div()
        .id("stage-back")
        .absolute()
        .left(BACK_LEFT)
        .top(BACK_TOP)
        .flex()
        .items_center()
        .gap(BACK_GAP)
        .h(BACK_HEIGHT)
        .text_size(BACK_SIZE)
        .font_weight(FontWeight::SEMIBOLD)
        .text_color(palette.primary())
        .cursor_pointer()
        .debug_selector(|| "stage-back".into())
        .on_click(move |_, window, cx| back(window, cx))
        .child(caret)
        .child("Back")
}

impl RenderOnce for StageHeader {
    fn render(
        self,
        _: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = Theme::of(cx);
        let palette = theme.palette(Surface::Window);
        let title = div()
            .font_family(theme.heading_family())
            .text_size(TITLE_SIZE)
            .line_height(TITLE_LINE)
            .text_center()
            .child(self.title);
        let paragraphs = self.paragraphs.into_iter();
        div()
            .relative()
            .flex()
            .flex_col()
            .flex_none()
            .items_center()
            .pt(TOP)
            .px(SIDE)
            .pb(BOTTOM)
            .rounded_t(CORNER)
            .bg(palette.background())
            .shadow(header_shadow(&palette))
            .debug_selector(|| "stage-header".into())
            .child(title)
            .children(paragraphs.map(|text| paragraph(text, &palette)))
            .children(self.back.map(|back| back_button(back, &palette)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::probe::open;

    fn height(
        cx: &mut TestAppContext,
        paragraphs: &'static [&'static str],
    ) -> f32 {
        let window = open(cx, move |_, _| {
            let mut header = StageHeader::new("Title".into());
            header.paragraphs = paragraphs.iter().map(|&text| text.into()).collect();
            div().w(px(640.0)).child(header)
        });
        let bounds = window.debug_bounds("stage-header").expect("the header");
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn the_header_pads_its_title_and_grows_by_a_line_and_a_gap_per_paragraph(
        cx: &mut TestAppContext
    ) {
        let bare = height(cx, &[]);
        let told = height(cx, &["One line."]);
        assert!((bare - (52.0 + 41.8 + 24.0)).abs() <= 1.0, "{bare}");
        assert!((told - bare - (10.0 + 20.925)).abs() <= 1.0, "{told}");
    }
}
