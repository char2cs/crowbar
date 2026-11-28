use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, ElementId, FontWeight, Hsla, InteractiveElement, IntoElement, ParentElement,
    Styled, div, px,
};
use ui::{FlickerSpinner, Icon, IconName, IconWeight, Surface, text_size};

use crate::tab::faded_label::FadedLabel;
use crate::tab::member_focus::MemberFocus;
use crate::tab::member_glyph::MemberGlyph;
use crate::tab::member_kind::MemberKind;
use crate::tab::member_view::MemberView;
use crate::tab::shell_look::ShellLook;
use crate::tab::tab_form::TabForm;

const GLYPH: f32 = 16.0;
const SPINNER: f32 = 14.0;
const GAP: f32 = 6.0;
const DIVIDER_HEIGHT: f32 = 16.0;
const DIVIDER_ALPHA: f32 = 0.2;
const DIMMED_ALPHA: f32 = 0.5;

pub(crate) fn member_strip(
    id: ElementId,
    members: Vec<MemberView>,
    (look, ink): (ShellLook, Hsla),
) -> impl Iterator<Item = AnyElement> {
    let alone = TabForm::of(members.len()) == TabForm::Joined;
    let surface = surface_of(look);
    members
        .into_iter()
        .enumerate()
        .flat_map(move |(index, member)| {
            let spinner = member
                .working
                .then(|| ElementId::from((id.clone(), format!("spin{index}"))));
            let spinner = spinner.map(|spinner| spinner_glyph(spinner, surface));
            let resting = alone.then(|| resting_glyph(&member, ink));
            let dimmed = dims(look, member.focus);
            let row = member_row(spinner.or(resting), &member, ink)
                .when(dimmed, |row| row.opacity(DIMMED_ALPHA));
            let before = (index > 0).then(|| divider(ink).into_any_element());
            before.into_iter().chain([row.into_any_element()])
        })
}

pub(crate) fn surface_of(look: ShellLook) -> Surface {
    match look {
        ShellLook::Active => Surface::Window,
        ShellLook::Idle | ShellLook::Lifted | ShellLook::MergeTarget => Surface::Chrome,
    }
}

fn dims(
    look: ShellLook,
    focus: MemberFocus,
) -> bool {
    look == ShellLook::Active && focus == MemberFocus::Dimmed
}

fn spinner_glyph(
    spinner_id: ElementId,
    surface: Surface,
) -> AnyElement {
    FlickerSpinner::new(spinner_id)
        .size(px(SPINNER))
        .on(surface)
        .into_any_element()
}

fn resting_glyph(
    member: &MemberView,
    ink: Hsla,
) -> AnyElement {
    let glyph = member.glyph.unwrap_or_else(|| kind_glyph(member.kind));
    Icon::new(glyph.icon)
        .weight(glyph.weight)
        .size(px(GLYPH))
        .color(glyph.color.unwrap_or(ink))
        .into_any_element()
}

fn kind_glyph(kind: MemberKind) -> MemberGlyph {
    let icon = match kind {
        MemberKind::Chat => IconName::ChatsCircle,
        MemberKind::Settings => IconName::Gear,
    };
    MemberGlyph {
        icon,
        weight: IconWeight::Regular,
        color: None,
    }
}

fn member_row(
    glyph: Option<AnyElement>,
    member: &MemberView,
    ink: Hsla,
) -> gpui::Div {
    div()
        .flex()
        .flex_1()
        .min_w_0()
        .items_center()
        .gap(px(GAP))
        .children(glyph)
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
