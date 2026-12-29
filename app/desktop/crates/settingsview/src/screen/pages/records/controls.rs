use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, InteractiveElement as _, IntoElement, ParentElement as _, Styled as _, div,
};
use settings::{Record, RecordAction, RecordFlag};
use ui::{Button, ButtonSize, ButtonVariant, IconName, Switch, Tooltip};

use crate::frame::element_id;
use crate::frame::icon_named;
use crate::interaction::Intent;
use crate::interaction::Sink;

pub(crate) fn flag_switch(
    sink: &Sink,
    (source, record): (&str, &Record),
    flag: &RecordFlag,
) -> impl IntoElement + use<> {
    let id = element_id("flag", &format!("{}-{}", record.id(), flag.id()));
    let selector = format!("flag-{}-{}", record.id(), flag.id());
    let toggled = flag_intent(source, record, flag.id());
    let sink = sink.clone();
    let switch = Switch::new(id, flag.is_on())
        .on_change(move |on, window, cx| sink.deliver(toggled(bool::from(on)), (window, cx)));
    div()
        .debug_selector(move || selector)
        .flex_none()
        .child(switch)
}

fn flag_intent(
    source: &str,
    record: &Record,
    flag: &str,
) -> impl Fn(bool) -> Intent + 'static {
    let (source, record, flag) = (source.to_owned(), record.id().to_owned(), flag.to_owned());
    move |on| Intent::Flag {
        source: source.clone(),
        record: record.clone(),
        flag: flag.clone(),
        on,
    }
}

pub(crate) fn action_buttons(
    sink: &Sink,
    (source, record): (&str, &Record),
) -> Vec<AnyElement> {
    record
        .offered_actions()
        .iter()
        .map(|action| action_button(sink, (source, record), action))
        .collect()
}

fn action_button(
    sink: &Sink,
    (source, record): (&str, &Record),
    action: &RecordAction,
) -> AnyElement {
    let name = format!("{}-{}", record.id(), action.id());
    let selector = format!("record-action-{name}");
    let intent = Intent::RunRecord {
        source: source.to_owned(),
        record: record.id().to_owned(),
        action: action.clone(),
    };
    let button = faced(element_id("record-action", &name), action)
        .variant(ButtonVariant::Outline)
        .on_click(sink.send(intent));
    let framed = div()
        .debug_selector(move || selector)
        .max_w_full()
        .min_w_0();
    match action.disabled_reason() {
        None => framed.child(button).into_any_element(),
        Some(reason) => {
            let tip = element_id("record-action-tip", &name);
            let button = Tooltip::new(tip, reason.to_owned(), button.disabled());
            framed.child(button).into_any_element()
        },
    }
}

fn faced(
    id: gpui::ElementId,
    action: &RecordAction,
) -> Button {
    let icon = action.icon().and_then(icon_named);
    let Some(label) = action.label() else {
        return Button::icon_only(id, icon.unwrap_or(IconName::Trash)).size(ButtonSize::Sm);
    };
    Button::new(id, label.to_owned())
        .boxed()
        .shrink()
        .size(ButtonSize::Slim)
        .when_some(icon, Button::icon)
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, px};
    use settings::{HOST_RECORDS, Records};

    use super::*;
    use crate::test_support::{backend, open_with};

    #[gpui::test]
    fn a_disabled_action_does_nothing_and_a_label_makes_a_28_pixel_button(cx: &mut TestAppContext) {
        let row = Record::new("dw", "Workflows")
            .action(RecordAction::text("restart", "Restart"))
            .action(RecordAction::text("uninstall", "Uninstall").disabled_because("Off first"));
        let backend = backend().with_records(HOST_RECORDS, Records::Ready(vec![row]));
        let (harness, cx) = open_with(cx, "hosts", backend);
        let off = cx.debug_bounds("record-action-dw-uninstall").unwrap();
        cx.simulate_click(off.center(), Modifiers::none());
        assert_eq!(harness.backend.commands().len(), 0);
        let on = cx.debug_bounds("record-action-dw-restart").unwrap();
        assert_eq!(on.size.height, px(28.0));
        cx.simulate_click(on.center(), Modifiers::none());
        assert_eq!(harness.backend.commands().len(), 1);
    }
}
