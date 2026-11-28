use std::sync::Arc;

use gpui::{App, RenderImage, Rgba, Window};
use ui::Appearance;

use crate::look::{FIELD_SIDE, GROUND_DOT, Look, device_side, square};

const OFFSET: f32 = -23.0;
const STEP: f32 = 6.0;
const RADIUS: f32 = 1.0;

type Key = (Appearance, u16);

#[derive(Debug, Default)]
pub(super) struct FieldGround {
    drawn: Option<(Key, Arc<RenderImage>)>,
}

impl FieldGround {
    pub(super) fn image(
        &mut self,
        look: &Look,
        (window, cx): (&mut Window, &mut App),
    ) -> Option<Arc<RenderImage>> {
        let scale = window.scale_factor();
        let key = (look.appearance(), device_side(FIELD_SIDE, scale));
        if self.drawn.as_ref().is_some_and(|(kept, _)| *kept == key) {
            return self.drawn();
        }
        if let Some((_, stale)) = self.drawn.take() {
            cx.drop_image(stale, Some(window));
        }
        let tone = look.tone(GROUND_DOT);
        let image = square(key.1, |at| {
            shade(at.map(|length| length / scale), scale, tone)
        });
        self.drawn = image.map(|image| (key, image));
        self.drawn()
    }

    pub(super) fn drawn(&self) -> Option<Arc<RenderImage>> {
        self.drawn.as_ref().map(|(_, image)| Arc::clone(image))
    }
}

fn shade(
    at: [f32; 2],
    scale: f32,
    tone: Rgba,
) -> Rgba {
    let [x, y] = at.map(|length| (length - OFFSET).rem_euclid(STEP) - STEP / 2.0);
    let coverage = ((RADIUS - x.hypot(y)) * scale + 0.5).clamp(0.0, 1.0);
    Rgba {
        a: tone.a * coverage,
        ..tone
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, rgba};
    use ui::{Theme, ThemeMode};

    use super::*;
    use crate::test_support::{Opened, open};
    use gradient::SpaceTheme;

    #[test]
    fn a_dot_sits_every_six_pixels_from_four() {
        const CASES: &[([f32; 2], bool)] = &[
            ([4.0, 4.0], true),
            ([10.0, 16.0], true),
            ([340.0, 340.0], true),
            ([7.0, 7.0], false),
            ([1.0, 4.0], false),
        ];
        for &(at, inked) in CASES {
            let shown = shade(at, 1.0, rgba(0x0000_00ff));
            assert_eq!(shown.a > 0.9, inked, "{at:?}: {shown:?}");
        }
    }

    fn ground(editor: &Opened<'_>) -> Arc<RenderImage> {
        let image = editor
            .picker
            .read_with(editor.window, |picker, _| picker.field.drawn());
        image.expect("a ground")
    }

    #[gpui::test]
    fn the_ground_is_redrawn_only_for_another_appearance(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let first = ground(&editor);
        editor.settle();
        assert_eq!(ground(&editor), first, "kept");
        editor.window.update(|_, cx| {
            Theme::default().with_mode(ThemeMode::Dark).install(cx);
        });
        editor.settle();
        assert_ne!(ground(&editor), first, "redrawn");
        editor.window.update(|window, _| {
            assert!(!window.has_image_atlas_entry(&first), "dropped");
        });
    }
}
