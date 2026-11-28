use gpui::{
    AnyElement, Div, ElementId, FontWeight, Hsla, InteractiveElement, IntoElement, ParentElement,
    Styled, StyledImage as _, div, img, px, rgb,
};
use sidebar::Mark;
use ui::{FlickerSpinner, Icon, IconName, Surface};

use crate::tab::member_kind::MemberKind;
use crate::tab::member_view::MemberView;
use crate::tab::strip_paint::StripPaint;

const GLYPH: f32 = 16.0;
const SPINNER: f32 = 12.0;
const SPINNER_MARGIN: f32 = 2.0;
const TILE: f32 = 16.0;
const TILE_CORNER: f32 = 5.0;
const TILE_LETTER: f32 = 10.0;
const TILE_EMOJI: f32 = 16.0;

pub(crate) fn member_icon(
    id: ElementId,
    member: &MemberView,
    paint: StripPaint,
) -> AnyElement {
    if member.working {
        return spinner(id, paint.look.surface()).into_any_element();
    }
    let tile = member
        .mark
        .as_ref()
        .and_then(|mark| mark_tile(mark, paint.on_tint));
    tile.unwrap_or_else(|| kind_glyph(member.kind, paint.ink))
        .into_any_element()
}

fn spinner(
    id: ElementId,
    surface: Surface,
) -> Div {
    div()
        .flex_none()
        .mx(px(SPINNER_MARGIN))
        .debug_selector(|| "tab-spinner".into())
        .child(FlickerSpinner::new(id).size(px(SPINNER)).on(surface))
}

fn mark_tile(
    mark: &Mark,
    on_tint: Hsla,
) -> Option<Div> {
    let tile = div()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(TILE))
        .rounded(px(TILE_CORNER))
        .debug_selector(|| "tab-mark".into());
    match mark {
        Mark::Letter { letter, tint } => Some(
            tile.bg(rgb(tint.rgb()))
                .text_size(px(TILE_LETTER))
                .font_weight(FontWeight::SEMIBOLD)
                .text_color(on_tint)
                .child(letter.to_string()),
        ),
        Mark::Emoji(text) => Some(tile.text_size(px(TILE_EMOJI)).child(text.clone())),
        Mark::Image(path) => Some(
            tile.child(
                img(path.clone())
                    .size(px(TILE))
                    .rounded(px(TILE_CORNER))
                    .object_fit(gpui::ObjectFit::Cover),
            ),
        ),
        Mark::Fallback => None,
    }
}

fn kind_icon(kind: MemberKind) -> IconName {
    match kind {
        MemberKind::Chat => IconName::ChatsCircle,
        MemberKind::Settings => IconName::Gear,
    }
}

fn kind_glyph(
    kind: MemberKind,
    ink: Hsla,
) -> Div {
    div()
        .flex_none()
        .debug_selector(|| "tab-glyph".into())
        .child(Icon::new(kind_icon(kind)).size(px(GLYPH)).color(ink))
}

#[cfg(test)]
mod tests {
    use gpui::black;

    use super::*;

    #[test]
    fn settings_wears_the_gear_and_a_thread_the_bubbles() {
        let cases = [
            (MemberKind::Chat, IconName::ChatsCircle),
            (MemberKind::Settings, IconName::Gear),
        ];
        for (kind, icon) in cases {
            assert_eq!(kind_icon(kind), icon, "{kind:?}");
        }
    }

    #[test]
    fn every_logo_but_the_fallback_has_a_tile() {
        let letter = Mark::Letter {
            letter: 'C',
            tint: sidebar::AvatarTint::Rose,
        };
        let cases = [
            (letter, true),
            (Mark::Emoji("x".into()), true),
            (Mark::Image("/logo.png".into()), true),
            (Mark::Fallback, false),
        ];
        for (mark, tiled) in cases {
            assert_eq!(mark_tile(&mark, black()).is_some(), tiled, "{mark:?}");
        }
    }
}
