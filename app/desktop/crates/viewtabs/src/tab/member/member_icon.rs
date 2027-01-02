use gpui::{
    AnyElement, Div, ElementId, FontWeight, Hsla, InteractiveElement, IntoElement, ParentElement,
    Styled, div, px, rgb,
};
use sidebar::Mark;
use ui::text_size;
use ui::{FlickerSpinner, Icon, IconName, Logo};

use crate::tab::member::member_kind::MemberKind;
use crate::tab::member::member_view::MemberView;
use crate::tab::paint::strip_paint::StripPaint;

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
) -> Option<AnyElement> {
    if member.working {
        return Some(spinner(id, paint.ink).into_any_element());
    }
    let icon = match member.kind {
        MemberKind::Settings => Some(gear(paint.ink)),
        MemberKind::Chat => member
            .mark
            .as_ref()
            .and_then(|mark| mark_tile(mark, paint.on_tint)),
    };
    icon.map(IntoElement::into_any_element)
}

fn spinner(
    id: ElementId,
    ink: Hsla,
) -> Div {
    div()
        .flex_none()
        .mx(px(SPINNER_MARGIN))
        .debug_selector(|| "tab-spinner".into())
        .text_color(ink)
        .child(FlickerSpinner::new(id).size(px(SPINNER)))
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
                .text_size(text_size::of(TILE_LETTER))
                .font_weight(FontWeight::SEMIBOLD)
                .text_color(on_tint)
                .child(letter.to_string()),
        ),
        Mark::Emoji(text) => Some(
            tile.text_size(text_size::of(TILE_EMOJI))
                .child(text.clone()),
        ),
        Mark::Image(path) => {
            Some(tile.child(Logo::new(path).size(px(TILE)).rounded(px(TILE_CORNER))))
        },
        Mark::Icon(_) | Mark::Fallback => None,
    }
}

fn gear(ink: Hsla) -> Div {
    div()
        .flex_none()
        .debug_selector(|| "tab-glyph".into())
        .child(Icon::new(IconName::Gear).size(px(GLYPH)).color(ink))
}

#[cfg(test)]
mod tests {
    use gpui::{Context, DevicePixels, Render, TestAppContext, Window, black};

    use super::*;

    struct Tiled(Mark);

    impl Render for Tiled {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().children(mark_tile(&self.0, black()))
        }
    }

    #[gpui::test]
    fn a_logo_is_rasterized_at_the_pixels_of_its_tile(cx: &mut TestAppContext) {
        const LOGO: &str = concat!(
            env!("CARGO_MANIFEST_DIR"),
            "/../gradient/assets/sand-bg.png"
        );
        let (_, cx) = cx.add_window_view(|_, _| Tiled(Mark::Image(LOGO.into())));
        cx.simulate_scale_factor_change(1.0);
        cx.run_until_parked();
        let tiles: Vec<_> = cx.update(|window, _| {
            let sprites = window.rendered_scene().polychrome_sprites.iter();
            sprites.map(|sprite| sprite.tile.bounds.size).collect()
        });
        assert_eq!(tiles, [gpui::size(DevicePixels(16), DevicePixels(16))]);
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
