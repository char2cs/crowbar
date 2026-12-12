use gpui::{
    AnyElement, FontWeight, Hsla, IntoElement, ParentElement, Pixels, Styled, div, px, rgb,
};
use sidebar::{AvatarTint, Mark};
use ui::{Icon, IconName, Logo, Palette, radius};

pub(crate) const SPACE_TILE: f32 = 18.0;
const SPACE_TILE_CORNER: f32 = 5.0;
const SMALL_BOX: f32 = 16.0;
const LARGE_BOX: f32 = 20.0;
const SMALL_TYPE: (f32, f32, f32) = (10.0, 16.0, 14.0);
const LARGE_TYPE: (f32, f32, f32) = (11.0, 18.0, 16.0);
const HEADLINE_TYPE: (f32, f32, f32) = (13.0, 20.0, 24.0);

pub(crate) fn avatar_color(tint: AvatarTint) -> Hsla {
    rgb(tint.rgb()).into()
}

fn type_sizes(size: Pixels) -> TypeSizes {
    let side = f32::from(size);
    if side <= SMALL_BOX {
        return SMALL_TYPE;
    }
    if side <= LARGE_BOX {
        return LARGE_TYPE;
    }
    HEADLINE_TYPE
}

fn letter_corner(size: Pixels) -> Pixels {
    if size == px(SPACE_TILE) {
        return px(SPACE_TILE_CORNER);
    }
    radius::SM
}

type TypeSizes = (f32, f32, f32);

pub(crate) fn mark_view(
    mark: &Mark,
    size: Pixels,
    palette: &Palette,
) -> AnyElement {
    typed_mark(mark, (size, type_sizes(size)), palette)
}

pub(crate) fn repo_mark_view(
    mark: &Mark,
    palette: &Palette,
) -> AnyElement {
    typed_mark(mark, (px(SPACE_TILE), SMALL_TYPE), palette)
}

pub(crate) fn built_in(name: &str) -> Option<IconName> {
    IconName::ALL.iter().copied().find(|icon| {
        std::path::Path::new(icon.path())
            .file_stem()
            .is_some_and(|stem| stem == name)
    })
}

fn typed_mark(
    mark: &Mark,
    (size, types): (Pixels, TypeSizes),
    palette: &Palette,
) -> AnyElement {
    let (letter_size, emoji_size, glyph_size) = types;
    let frame = div()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(size);
    match mark {
        Mark::Letter { letter, tint } => frame
            .rounded(letter_corner(size))
            .bg(avatar_color(*tint))
            .text_size(px(letter_size))
            .font_weight(FontWeight::BOLD)
            .text_color(palette.primary_foreground())
            .child(letter.to_string())
            .into_any_element(),
        Mark::Emoji(text) => frame
            .text_size(px(emoji_size))
            .child(text.clone())
            .into_any_element(),
        Mark::Image(path) => frame
            .child(Logo::new(path).size(size).rounded(radius::MD))
            .into_any_element(),
        Mark::Icon(name) => frame
            .child(
                Icon::new(built_in(name).unwrap_or(IconName::Books))
                    .size(px(glyph_size))
                    .color(palette.foreground()),
            )
            .into_any_element(),
        Mark::Fallback => frame
            .child(
                Icon::new(IconName::Books)
                    .size(px(glyph_size))
                    .color(palette.foreground()),
            )
            .into_any_element(),
    }
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use gpui::{DevicePixels, TestAppContext, px};
    use ui::{Surface, Theme};

    use super::*;
    use sidebar::AvatarTint;

    use crate::test_support::{measure, mount};

    fn height_of(
        cx: &mut TestAppContext,
        mark: Mark,
    ) -> f32 {
        let bounds = measure(cx, move |_, cx| {
            let palette = &Theme::of(cx).palette(Surface::Chrome);
            mark_view(&mark, px(20.0), palette)
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn every_kind_of_mark_fills_its_square(cx: &mut TestAppContext) {
        let marks = [
            Mark::Letter {
                letter: 'D',
                tint: AvatarTint::Slate,
            },
            Mark::Emoji("x".into()),
            Mark::Image(PathBuf::from("/nonexistent.png")),
            Mark::Icon("git-branch".into()),
            Mark::Fallback,
        ];
        for mark in marks {
            assert_eq!(height_of(cx, mark.clone()), 20.0, "{mark:?}");
        }
    }

    #[gpui::test]
    fn a_logo_is_rasterized_at_the_pixels_of_its_box(cx: &mut TestAppContext) {
        const LOGO: &str = concat!(
            env!("CARGO_MANIFEST_DIR"),
            "/../gradient/assets/sand-bg.png"
        );
        let cx = mount(cx, |_, cx| {
            let palette = &Theme::of(cx).palette(Surface::Chrome);
            mark_view(&Mark::Image(PathBuf::from(LOGO)), px(20.0), palette)
        });
        cx.simulate_scale_factor_change(1.0);
        cx.run_until_parked();
        let tiles: Vec<_> = cx.update(|window, _| {
            let sprites = window.rendered_scene().polychrome_sprites.iter();
            sprites.map(|sprite| sprite.tile.bounds.size).collect()
        });
        assert_eq!(tiles, [gpui::size(DevicePixels(20), DevicePixels(20))]);
    }

    const ALL: [AvatarTint; 8] = [
        AvatarTint::Rose,
        AvatarTint::Amber,
        AvatarTint::Emerald,
        AvatarTint::Cyan,
        AvatarTint::Indigo,
        AvatarTint::Violet,
        AvatarTint::Slate,
        AvatarTint::Pink,
    ];

    type Sizes = (f32, f32, f32);

    const TYPE_CASES: [(f32, Sizes); 3] = [
        (16.0, (10.0, 16.0, 14.0)),
        (20.0, (11.0, 18.0, 16.0)),
        (24.0, (13.0, 20.0, 24.0)),
    ];

    #[test]
    fn letters_emoji_and_the_books_glyph_grow_with_the_box_as_develops_sizes() {
        for (side, sizes) in TYPE_CASES {
            assert_eq!(type_sizes(px(side)), sizes, "{side}");
        }
    }

    #[test]
    fn a_space_tile_has_tighter_corners_than_the_other_marks() {
        assert_eq!(letter_corner(px(SPACE_TILE)), px(5.0));
        assert_eq!(letter_corner(px(20.0)), radius::SM);
    }

    #[test]
    fn every_tint_is_opaque() {
        for tint in ALL {
            assert!(
                (avatar_color(tint).a - 1.0).abs() < f32::EPSILON,
                "{tint:?}"
            );
        }
    }
}
