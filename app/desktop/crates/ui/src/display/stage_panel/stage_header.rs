use crate::foundation::design::tokens::text::text_size;
use std::rc::Rc;

use gpui::{
    App, Div, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _, Pixels,
    RenderOnce, SharedString, Stateful, StatefulInteractiveElement as _, Styled as _, Window, div,
    px,
};

use crate::display::stage_panel::stage_pose::StagePose;
use crate::display::stage_panel::stage_shadow::header_shadow;
use crate::foundation::ClickTarget as _;
use crate::foundation::{Icon, IconName, Palette, Surface, Theme};

const CORNER: Pixels = px(20.0);
const TOP: Pixels = px(52.0);
const SIDE: Pixels = px(56.0);
const BOTTOM: Pixels = px(24.0);
const TITLE_SIZE: gpui::Rems = text_size::of(38.0);
const TITLE_LINE: gpui::Rems = text_size::of(41.8);
const PARAGRAPH_SIZE: gpui::Rems = text_size::of(13.5);
const PARAGRAPH_LINE: gpui::Rems = text_size::of(20.925);
const PARAGRAPH_WIDTH: Pixels = px(460.0);
const PARAGRAPH_GAP: Pixels = px(10.0);
const BACK_LEFT: Pixels = px(22.0);
const BACK_TOP: Pixels = px(18.0);
const BACK_HEIGHT: Pixels = px(24.0);
const BACK_GAP: Pixels = px(4.0);
const BACK_SIZE: gpui::Rems = text_size::of(13.0);

type Back = Rc<dyn Fn(&mut Window, &mut App)>;
type Poses = Rc<dyn Fn(usize) -> StagePose>;

#[derive(IntoElement)]
pub(super) struct StageHeader {
    pub(super) title: SharedString,
    pub(super) paragraphs: Vec<SharedString>,
    pub(super) back: Option<Back>,
    pub(super) poses: Option<Poses>,
}

impl StageHeader {
    pub(super) fn new(title: SharedString) -> Self {
        Self {
            title,
            paragraphs: Vec::new(),
            back: None,
            poses: None,
        }
    }
}

fn posed(
    child: Div,
    poses: Option<&Poses>,
    index: usize,
) -> Div {
    let pose = poses.map_or(StagePose::REST, |poses| poses(index));
    child.relative().left(px(pose.offset_x)).opacity(pose.alpha)
}

fn heading(
    text: SharedString,
    family: &'static str,
) -> Div {
    div()
        .font_family(family)
        .text_size(TITLE_SIZE)
        .line_height(TITLE_LINE)
        .text_center()
        .debug_selector(|| "stage-title".into())
        .child(text)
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
    let caret = Icon::new(IconName::CaretLeft).color(palette.pane_accent());
    div()
        .id("stage-back")
        .occlude()
        .absolute()
        .left(BACK_LEFT)
        .top(BACK_TOP)
        .flex()
        .items_center()
        .gap(BACK_GAP)
        .h(BACK_HEIGHT)
        .text_size(BACK_SIZE)
        .font_weight(FontWeight::SEMIBOLD)
        .text_color(palette.pane_accent())
        .cursor_pointer()
        .debug_selector(|| "stage-back".into())
        .click_target()
        .on_click(move |_, window, cx| back(window, cx))
        .child(caret)
        .child("Back")
}

impl RenderOnce for StageHeader {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let poses = self.poses;
        let title = posed(
            heading(self.title, theme.heading_family()),
            poses.as_ref(),
            0,
        );
        let paragraphs = (1..)
            .zip(self.paragraphs)
            .map(|(index, text)| posed(paragraph(text, &palette), poses.as_ref(), index));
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
            .children(paragraphs)
            .children(self.back.map(|back| back_button(back, &palette)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::testing::test_support::probe::open;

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
