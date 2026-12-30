mod button;
pub(super) mod cluster_spec;
pub(super) mod menu_anchor;
pub(super) mod row_report;
pub(super) mod row_verb;

use gpui::{
    AnyElement, Div, ElementId, InteractiveElement, IntoElement, ParentElement, SharedString,
    Stateful, StatefulInteractiveElement, Styled, div, px,
};
use sidebar::{Intent, Nesting, RowId};
use slotview::Hover;
use ui::{Icon, IconName, Tooltip};

use crate::panels::chats::row_elements::row_cluster::button::ButtonState;
use crate::panels::chats::row_elements::row_cluster::button::action_button;
use crate::panels::chats::row_elements::row_cluster::button::{VERB_ICON, button_frame};
use crate::panels::chats::row_elements::row_cluster::cluster_spec::ClusterSpec;
use crate::panels::chats::row_elements::row_cluster::menu_anchor::MenuAnchor;
use crate::panels::chats::row_elements::row_cluster::row_report::report;
use crate::panels::chats::row_elements::row_cluster::row_verb::{RowVerb, off_tooltip};
use crate::sidebar::RowAction;

const MENU_ICON: f32 = 14.0;
const CLUSTER_GAP: f32 = 6.0;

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

pub(crate) fn resting_caret(spec: &ClusterSpec<'_>) -> Option<Div> {
    spec.row.only_unfolds().then(|| {
        div()
            .debug_selector(|| "row-caret".into())
            .flex_none()
            .child(fold_button(spec))
    })
}

pub(crate) fn own_action_buttons(spec: &ClusterSpec<'_>) -> Vec<AnyElement> {
    RowVerb::hover_items(spec.row)
        .into_iter()
        .filter_map(|item| match item {
            Hover::Action(action) => Some(action_button(spec, &action)),
            Hover::Core(_) => None,
        })
        .collect()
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
    let button = match verb.intent(spec.row) {
        Some(intent) => frame.on_click(report(&spec.handler, RowAction::Intent(intent))),
        None => with_repo_menu(frame, spec),
    };
    Tooltip::new(id, verb.tooltip(spec.row), button).into_any_element()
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

fn fold_hint(spec: &ClusterSpec<'_>) -> String {
    let name = spec.row.shown_label();
    if spec.unfolded > 0.0 {
        return format!("Collapse {name}");
    }
    format!("Expand {name}")
}

fn fold_button(spec: &ClusterSpec<'_>) -> impl IntoElement {
    let id = ElementId::from(SharedString::from(format!("fold-{}", spec.group)));
    let action = RowAction::Intent(Intent::ToggleFold(spec.row.id.clone()));
    let button = button_frame(id.clone(), spec, ButtonState::Live)
        .child(
            Icon::new(IconName::CaretRightBold)
                .size(px(VERB_ICON))
                .color(spec.palette.muted_foreground())
                .rotate(caret_turn(spec.unfolded)),
        )
        .on_click(report(&spec.handler, action));
    Tooltip::new(id, fold_hint(spec), button)
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{SharedString, TestAppContext};
    use ui::{Surface, Theme};

    use super::*;
    use sidebar::Row;

    use crate::panels::chats::row_elements::pointer::{hovered_by, row_hover};
    use crate::panels::chats::row_elements::row_shell::row_shell;
    use crate::sidebar::RowHandler;
    use crate::test_support::{chat, hover, mount, recording_handler};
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

    #[test]
    fn a_fold_says_what_the_next_press_does() {
        let (handler, _) = recording_handler();
        let palette = Theme::default().palette(Surface::Chrome);
        let row = chat("src");
        let cases = [(0.0, "Expand src"), (1.0, "Collapse src")];
        for (unfolded, expected) in cases {
            let mut spec = spec_of(&row, &palette, &handler);
            spec.unfolded = unfolded;
            assert_eq!(fold_hint(&spec), expected);
        }
    }

    const HINTS: &[(&str, &str)] = &[
        ("verb-row-Remove", "tooltip-verb-row-Remove"),
        ("verb-row-Thread", "tooltip-verb-row-Thread"),
        ("fold-row", "tooltip-fold-row"),
    ];

    fn parent_cluster(cx: &mut TestAppContext) -> &mut gpui::VisualTestContext {
        let (handler, _) = recording_handler();
        let mut row = chat("Refactor");
        row.nesting = Nesting::Parent;
        mount(cx, move |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            cluster(&spec_of(&row, palette, &handler))
        })
    }

    #[gpui::test]
    fn every_icon_button_of_a_row_says_what_it_does(cx: &mut TestAppContext) {
        for (target, tooltip) in HINTS {
            let cx = parent_cluster(&mut *cx);
            hover(cx, target);
            assert!(cx.debug_bounds(tooltip).is_some(), "{target}");
        }
    }

    #[gpui::test]
    fn the_cluster_takes_room_from_the_label_only_while_hovered(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let row = chat("Refactor");
        let cx = mount(cx, move |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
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
