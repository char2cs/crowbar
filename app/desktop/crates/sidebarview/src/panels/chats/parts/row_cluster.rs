mod action_button;
mod action_icon;
mod button_state;
pub(super) mod cluster_spec;
pub(super) mod menu_anchor;
pub(super) mod row_report;
pub(super) mod row_verb;

use gpui::{
    AnyElement, Div, ElementId, InteractiveElement, IntoElement, MouseButton, ParentElement,
    SharedString, Stateful, StatefulInteractiveElement, StyleRefinement, Styled, div, px,
};
use sidebar::{Intent, Nesting, RowId};
use slotview::Hover;
use ui::{ClickTarget as _, Icon, IconName, Tooltip, radius};

use crate::panels::chats::parts::row_cluster::action_button::action_button;
use crate::panels::chats::parts::row_cluster::button_state::ButtonState;
use crate::panels::chats::parts::row_cluster::cluster_spec::ClusterSpec;
use crate::panels::chats::parts::row_cluster::menu_anchor::MenuAnchor;
use crate::panels::chats::parts::row_cluster::row_report::report;
use crate::panels::chats::parts::row_cluster::row_verb::{RowVerb, off_tooltip};
use crate::sidebar::RowAction;

const BUTTON_PADDING: f32 = 6.0;
const VERB_ICON: f32 = 12.0;
const MENU_ICON: f32 = 14.0;
const CLUSTER_GAP: f32 = 6.0;
const DISABLED_OPACITY: f32 = 0.4;

pub(crate) fn cluster(spec: &ClusterSpec<'_>) -> Div {
    let buttons = RowVerb::hover_items(spec.row)
        .into_iter()
        .map(|item| match item {
            Hover::Core(verb) => verb_button(spec, verb),
            Hover::Action(action) => action_button(spec, &action),
        });
    let fold = (spec.row.nesting == Nesting::Parent).then(|| fold_button(spec));
    div()
        .debug_selector(|| "row-buttons".into())
        .flex()
        .flex_none()
        .items_center()
        .gap(px(CLUSTER_GAP))
        .children(buttons)
        .children(fold)
}

fn button_frame(
    id: ElementId,
    spec: &ClusterSpec<'_>,
    state: ButtonState,
) -> Stateful<Div> {
    let palette = spec.palette;
    let hovered = move |style: StyleRefinement| {
        style
            .bg(palette.sidebar_element_hover())
            .text_color(palette.foreground())
    };
    let frame = div()
        .id(id)
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .p(px(BUTTON_PADDING))
        .rounded(radius::LG)
        .text_color(palette.muted_foreground())
        .on_mouse_down(MouseButton::Left, |_, window, cx| {
            window.prevent_default();
            cx.stop_propagation();
        })
        .click_target();
    match state {
        ButtonState::Live => frame.cursor_pointer().hover(hovered),
        ButtonState::Inert => frame.opacity(DISABLED_OPACITY),
    }
}

fn verb_button(
    spec: &ClusterSpec<'_>,
    verb: RowVerb,
) -> AnyElement {
    let size = match verb {
        RowVerb::RepoMenu => px(MENU_ICON),
        _ => px(VERB_ICON),
    };
    let id = ElementId::from(SharedString::from(format!("verb-{}-{verb:?}", spec.group)));
    let disabled = off_tooltip(spec.row).filter(|_| verb == RowVerb::Thread);
    let frame = button_frame(id.clone(), spec, ButtonState::of(disabled.as_ref()))
        .child(Icon::new(verb.icon()).size(size));
    if let Some(reason) = disabled {
        return Tooltip::new(id, reason, frame).into_any_element();
    }
    match verb.intent(spec.row) {
        Some(intent) => frame
            .on_click(report(&spec.handler, RowAction::Intent(intent)))
            .into_any_element(),
        None => with_repo_menu(frame, spec).into_any_element(),
    }
}

fn with_repo_menu(
    frame: Stateful<Div>,
    spec: &ClusterSpec<'_>,
) -> Stateful<Div> {
    let anchor = MenuAnchor::default();
    frame
        .relative()
        .child(anchor.probe())
        .on_click(repo_menu(spec, anchor))
}

fn repo_menu_action(
    row: &RowId,
    at: gpui::Point<gpui::Pixels>,
) -> RowAction {
    RowAction::RepoMenu {
        row: row.clone(),
        at,
    }
}

fn repo_menu(
    spec: &ClusterSpec<'_>,
    anchor: MenuAnchor,
) -> impl Fn(&gpui::ClickEvent, &mut gpui::Window, &mut gpui::App) + 'static {
    let (handler, row) = (std::rc::Rc::clone(&spec.handler), spec.row.id.clone());
    move |_, window, cx| {
        cx.stop_propagation();
        handler(repo_menu_action(&row, anchor.below()), window, cx);
    }
}

fn caret_turn(unfolded: f32) -> f32 {
    std::f32::consts::FRAC_PI_2 * unfolded
}

fn fold_button(spec: &ClusterSpec<'_>) -> impl IntoElement {
    let id = ElementId::from(SharedString::from(format!("fold-{}", spec.group)));
    let action = RowAction::Intent(Intent::ToggleFold(spec.row.id.clone()));
    button_frame(id, spec, ButtonState::Live)
        .child(
            Icon::new(IconName::CaretRightBold)
                .size(px(VERB_ICON))
                .color(spec.palette.muted_foreground())
                .rotate(caret_turn(spec.unfolded)),
        )
        .on_click(report(&spec.handler, action))
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{SharedString, TestAppContext};
    use ui::{Surface, Theme};

    use super::*;
    use sidebar::Row;

    use crate::panels::chats::parts::row_hover::{hovered_by, row_hover};
    use crate::panels::chats::parts::row_shell::row_shell;
    use crate::sidebar::RowHandler;
    use crate::test_support::{chat, mount, recording_handler};
    use gpui::{InteractiveElement, ParentElement, Styled, div, point};

    fn spec_of<'a>(
        row: &'a Row,
        palette: &'a ui::Palette,
        handler: &RowHandler,
    ) -> ClusterSpec<'a> {
        ClusterSpec {
            row,
            group: SharedString::from("row"),
            unfolded: 1.0,
            palette,
            handler: Rc::clone(handler),
        }
    }

    #[test]
    fn the_caret_turns_with_the_unfolded_share() {
        for (unfolded, degrees) in [(0.0, 0.0_f32), (0.5, 45.0), (1.0, 90.0)] {
            let turn = caret_turn(unfolded).to_degrees();
            assert!((turn - degrees).abs() < 1e-3, "{unfolded}: {turn}");
        }
    }

    #[gpui::test]
    fn the_cluster_takes_room_from_the_label_only_while_hovered(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let row = chat("Refactor");
        let cx = mount(cx, move |window, cx| {
            let palette = &Theme::of(cx).palette(Surface::Chrome);
            let id = ElementId::from("row");
            let hover = row_hover(&id, window, cx);
            let shown = *hover.read(cx) == ui::Pose::On;
            let label = div().flex_1().h_full().debug_selector(|| "label".into());
            let buttons = shown.then(|| cluster(&spec_of(&row, palette, &handler)));
            hovered_by(row_shell(id, 0, palette), &hover)
                .child(label)
                .children(buttons)
        });
        let width = |cx: &mut gpui::VisualTestContext| {
            f32::from(cx.debug_bounds("label").unwrap_or_default().size.width)
        };
        let resting = width(cx);
        cx.simulate_mouse_move(point(px(40.0), px(18.0)), None, gpui::Modifiers::none());
        cx.run_until_parked();
        let hovered = width(cx);
        assert_eq!(resting, 294.0 - 2.0 * (6.0 + 6.0 + 1.0), "resting");
        assert!(hovered < resting - 40.0, "hovered {hovered}");
    }
}
