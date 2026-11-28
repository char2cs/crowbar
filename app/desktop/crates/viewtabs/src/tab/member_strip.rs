use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, ElementId, FontWeight, Hsla, InteractiveElement, IntoElement, ParentElement,
    Styled, div, px,
};
use ui::text_size;

use crate::tab::faded_label::FadedLabel;
use crate::tab::member_focus::MemberFocus;
use crate::tab::member_icon::member_icon;
use crate::tab::member_view::MemberView;
use crate::tab::shell_look::ShellLook;
use crate::tab::strip_paint::StripPaint;

const GAP: f32 = 6.0;
const DIVIDER_HEIGHT: f32 = 16.0;
const DIVIDER_ALPHA: f32 = 0.2;
const DIMMED_ALPHA: f32 = 0.5;

pub(crate) fn member_strip(
    id: ElementId,
    members: Vec<MemberView>,
    paint: StripPaint,
) -> impl Iterator<Item = AnyElement> {
    members
        .into_iter()
        .enumerate()
        .flat_map(move |(index, member)| {
            let spinner = ElementId::from((id.clone(), format!("spin{index}")));
            let icon = member_icon(spinner, &member, paint);
            let dimmed = dims(paint.look, member.focus);
            let row =
                member_row(icon, &member, paint.ink).when(dimmed, |row| row.opacity(DIMMED_ALPHA));
            let before = (index > 0).then(|| divider(paint.ink).into_any_element());
            before.into_iter().chain([row.into_any_element()])
        })
}

fn dims(
    look: ShellLook,
    focus: MemberFocus,
) -> bool {
    look == ShellLook::Active && focus == MemberFocus::Dimmed
}

fn member_row(
    icon: AnyElement,
    member: &MemberView,
    ink: Hsla,
) -> gpui::Div {
    div()
        .flex()
        .flex_1()
        .min_w_0()
        .items_center()
        .gap(px(GAP))
        .child(icon)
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
        .text_size(text_size::SM - px(1.0))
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
            (ShellLook::Lifted, MemberFocus::Dimmed, false),
        ];
        for (look, focus, expected) in cases {
            assert_eq!(dims(look, focus), expected, "{look:?} {focus:?}");
        }
    }
}
