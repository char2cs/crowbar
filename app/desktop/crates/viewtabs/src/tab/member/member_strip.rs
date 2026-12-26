use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, ElementId, FontWeight, Hsla, InteractiveElement, IntoElement, MouseButton,
    ParentElement, Styled, div, px,
};
use ui::text_size;

use crate::tab::MemberPress;
use crate::tab::member::member_focus::MemberFocus;
use crate::tab::member::member_icon::member_icon;
use crate::tab::member::member_view::MemberView;
use crate::tab::paint::faded_label::FadedLabel;
use crate::tab::paint::shell_look::ShellLook;
use crate::tab::paint::strip_paint::StripPaint;

const GAP: f32 = 6.0;
const DIVIDER_HEIGHT: f32 = 16.0;
const DIVIDER_ALPHA: f32 = 0.2;
const DIMMED_ALPHA: f32 = 0.5;
const LABEL_POINTS: f32 = 13.0;

pub(crate) fn member_strip(
    id: ElementId,
    members: Vec<MemberView>,
    (paint, on_press): (StripPaint, Option<MemberPress>),
) -> impl Iterator<Item = AnyElement> {
    members
        .into_iter()
        .enumerate()
        .flat_map(move |(index, member)| {
            let spinner = ElementId::from((id.clone(), format!("spin{index}")));
            let row = member_element(&member, spinner, paint);
            let row = pressable(row, index, on_press.clone());
            let before = (index > 0).then(|| divider(paint.ink).into_any_element());
            before.into_iter().chain([row.into_any_element()])
        })
}

fn member_element(
    member: &MemberView,
    spinner: ElementId,
    paint: StripPaint,
) -> gpui::Div {
    let icon = member_icon(spinner, member, paint);
    let dimmed = dims(paint.look, member.focus);
    member_row(icon, member, paint.ink).when(dimmed, |row| row.opacity(DIMMED_ALPHA))
}

fn pressable(
    row: gpui::Div,
    index: usize,
    on_press: Option<MemberPress>,
) -> gpui::Div {
    let Some(press) = on_press else {
        return row;
    };
    row.on_mouse_down(MouseButton::Left, move |event, _, cx| {
        press(index, event, cx);
    })
}

fn dims(
    look: ShellLook,
    focus: MemberFocus,
) -> bool {
    look == ShellLook::Active && focus == MemberFocus::Dimmed
}

fn member_row(
    icon: Option<AnyElement>,
    member: &MemberView,
    ink: Hsla,
) -> gpui::Div {
    let pane = member.pane.clone();
    div()
        .debug_selector(move || format!("tab-member-{pane}"))
        .flex()
        .flex_1()
        .min_w_0()
        .items_center()
        .gap(px(GAP))
        .children(icon)
        .child(label(member, ink))
}

fn label(
    member: &MemberView,
    ink: Hsla,
) -> impl IntoElement {
    div()
        .flex_1()
        .min_w_0()
        .debug_selector(|| "tab-label".into())
        .text_size(text_size::of(LABEL_POINTS))
        .font_weight(FontWeight::MEDIUM)
        .text_color(ink)
        .when(member.provisional, Styled::italic)
        .child(FadedLabel::new(&member.label))
}

fn divider(ink: Hsla) -> impl IntoElement {
    div()
        .flex_none()
        .w(px(1.0))
        .h(px(DIVIDER_HEIGHT))
        .bg(ink.opacity(DIVIDER_ALPHA))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_active_tab_dims_its_unfocused_members() {
        let cases = [
            (ShellLook::Active, MemberFocus::Dimmed, true),
            (ShellLook::Active, MemberFocus::Focused, false),
            (ShellLook::Idle, MemberFocus::Dimmed, false),
        ];
        for (look, focus, expected) in cases {
            assert_eq!(dims(look, focus), expected, "{look:?} {focus:?}");
        }
    }
}
