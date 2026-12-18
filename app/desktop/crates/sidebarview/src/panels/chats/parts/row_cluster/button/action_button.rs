use std::rc::Rc;

use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, App, ClickEvent, ElementId, IntoElement, ParentElement, SharedString,
    StatefulInteractiveElement, Window, div, px,
};
use sidebar::{Command, Intent};
use slotview::Action;
use ui::{AlertRequest, Icon, NativeAlert, Tooltip};

use crate::chrome::confirm_request;
use crate::panels::chats::parts::row_cluster::button::ButtonState;
use crate::panels::chats::parts::row_cluster::button::action_icon;
use crate::panels::chats::parts::row_cluster::button::{VERB_ICON, button_frame};
use crate::panels::chats::parts::row_cluster::cluster_spec::ClusterSpec;
use crate::sidebar::RowAction;

pub(in crate::panels::chats::parts::row_cluster) fn action_button(
    spec: &ClusterSpec<'_>,
    action: &Action,
) -> AnyElement {
    let id = ElementId::from(SharedString::from(format!(
        "action-{}-{}",
        spec.group, action.id
    )));
    let disabled = (!action.enabled).then_some(&action.label);
    let frame = button_frame(id.clone(), spec, ButtonState::of(disabled)).child(face(action));
    let frame = frame.when(action.enabled, |frame| frame.on_click(run(spec, action)));
    Tooltip::new(id, action.tooltip_text(), frame).into_any_element()
}

fn face(action: &Action) -> AnyElement {
    match action.icon.as_deref().and_then(action_icon) {
        Some(name) => Icon::new(name).size(px(VERB_ICON)).into_any_element(),
        None => div().child(action.label.clone()).into_any_element(),
    }
}

fn run(
    spec: &ClusterSpec<'_>,
    action: &Action,
) -> impl Fn(&ClickEvent, &mut Window, &mut App) + 'static {
    let handler = Rc::clone(&spec.handler);
    let intent = Intent::Send(Command::RunRowAction {
        row: spec.row.id.clone(),
        extension: action.extension.clone(),
        action: action.id.clone(),
    });
    let confirm = action.confirm.clone();
    move |_, window, cx| {
        cx.stop_propagation();
        let sent = RowAction::Intent(intent.clone());
        let handler = Rc::clone(&handler);
        let then = move |window: &mut Window, cx: &mut App| handler(sent, window, cx);
        match &confirm {
            Some(confirm) => ask_first(confirm_request(confirm), then, (window, cx)),
            None => then(window, cx),
        }
    }
}

fn ask_first(
    request: AlertRequest,
    then: impl FnOnce(&mut Window, &mut App) + 'static,
    (window, cx): (&mut Window, &mut App),
) {
    let answer = NativeAlert::ask(request, window, cx);
    window
        .spawn(cx, async move |cx| {
            let accepted = answer.await == Some(AlertRequest::GO);
            accepted.then(|| cx.update(then));
        })
        .detach();
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, Task, TestAppContext, point};
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::{chat, mount, recording_handler};

    const MANIFEST: &str = r#"[
        {"id":"git.discard","placement":"hover","on":"always","label":"Discard","icon":"x",
         "confirm":{"title":"Discard {branch}?","confirmLabel":"Discard","destructive":true}},
        {"id":"git.retry","placement":"hover","on":"always","label":"Retry","icon":"arrow-clockwise"}
    ]"#;

    fn declared(id: &str) -> Action {
        let all = Action::read_all(MANIFEST).unwrap_or_default();
        let found = all.into_iter().find(|action| action.id == id);
        let Some(action) = found else {
            panic!("{id} declared");
        };
        action.of_extension("git", "Git")
    }

    fn spec_of<'a>(
        row: &'a sidebar::Row,
        palette: &'a ui::Palette,
        handler: &crate::sidebar::RowHandler,
    ) -> ClusterSpec<'a> {
        ClusterSpec {
            row,
            group: SharedString::from("row"),
            unfolded: 1.0,
            palette,
            handler: Rc::clone(handler),
        }
    }

    fn answering(pressed: Option<usize>) -> ui::AskAlert {
        Rc::new(move |_, _, _| Task::ready(pressed))
    }

    fn click(
        action: Action,
        pressed: Option<usize>,
        cx: &mut TestAppContext,
    ) -> Vec<RowAction> {
        let (handler, seen) = recording_handler();
        let row = chat("feature");
        let cx = mount(cx, move |_, cx| {
            let palette = Theme::of(cx).palette(Surface::Chrome);
            action_button(&spec_of(&row, &palette, &handler), &action)
        });
        cx.update(|_, cx| cx.set_global(NativeAlert::new(answering(pressed))));
        cx.simulate_click(point(px(12.0), px(12.0)), Modifiers::none());
        cx.run_until_parked();
        seen.borrow().clone()
    }

    fn sent(
        extension: &str,
        action: &str,
    ) -> RowAction {
        RowAction::Intent(Intent::Send(Command::RunRowAction {
            row: sidebar::RowId::from("chat"),
            extension: extension.to_owned(),
            action: action.to_owned(),
        }))
    }

    #[gpui::test]
    fn a_click_runs_the_declared_item_on_its_row(cx: &mut TestAppContext) {
        let seen = click(declared("git.retry"), None, cx);
        assert_eq!(seen, vec![sent("git", "git.retry")]);
    }

    #[gpui::test]
    fn a_disabled_item_stays_drawn_and_sends_nothing(cx: &mut TestAppContext) {
        let off = Action {
            enabled: false,
            ..declared("git.retry")
        };
        assert_eq!(click(off, None, cx), vec![]);
    }

    #[gpui::test]
    fn a_confirmed_item_runs_only_after_the_native_confirm_is_accepted(cx: &mut TestAppContext) {
        let accepted = click(declared("git.discard"), Some(AlertRequest::GO), cx);
        assert_eq!(accepted, vec![sent("git", "git.discard")]);
    }

    #[gpui::test]
    fn a_refused_confirm_sends_nothing(cx: &mut TestAppContext) {
        assert_eq!(click(declared("git.discard"), None, cx), vec![]);
    }
}
