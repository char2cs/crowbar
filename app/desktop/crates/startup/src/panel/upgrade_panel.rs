use gpui::{App, Div, ParentElement as _, Pixels, Styled as _, Window, div, px};
use ui::text_size;
use ui::{StagePanel, Surface, Theme};

use crate::flip_board::{BoardRun, FlipBoard};
use crate::host_contract::report::MigrationStep;

const TITLE: &str = "Crowbar is upgrading its data";
const PARAGRAPH: &str = "Crowbar opens as soon as this finishes.";
const NOW_TOP: Pixels = px(34.0);
const NOW_GAP: Pixels = px(4.0);
const NAME_TEXT: gpui::Rems = text_size::of(28.0);
const NAME_LINE: gpui::Rems = text_size::of(34.0);
const PLACE_TEXT: gpui::Rems = text_size::of(12.0);

fn place(step: &MigrationStep) -> String {
    format!("Step {} of {}", step.index(), step.total())
}

fn now(
    step: &MigrationStep,
    window: &Window,
    cx: &App,
) -> Div {
    let theme = Theme::of(window, cx);
    let name = div()
        .font_family(theme.heading_family())
        .text_size(NAME_TEXT)
        .line_height(NAME_LINE)
        .child(step.name().to_owned());
    let counted = div()
        .text_size(PLACE_TEXT)
        .text_color(theme.palette(Surface::Window).muted_foreground())
        .child(place(step));
    div()
        .flex()
        .flex_col()
        .items_center()
        .gap(NOW_GAP)
        .mt(NOW_TOP)
        .child(name)
        .child(counted)
}

pub(crate) fn upgrade_panel(
    step: &MigrationStep,
    window: &Window,
    cx: &App,
) -> StagePanel {
    let body = div()
        .flex()
        .flex_col()
        .items_center()
        .child(FlipBoard::new(step, BoardRun::Running))
        .child(now(step, window, cx));
    StagePanel::new(TITLE).paragraph(PARAGRAPH).body(body)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_step_s_place_is_counted_without_a_percentage() {
        let step = MigrationStep::new(6, "index chats", 2, 5);
        assert_eq!(place(&step), "Step 2 of 5");
    }
}
