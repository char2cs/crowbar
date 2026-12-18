mod dial;
use dial::face_cache;
use dial::knob_dial;
use dial::tick_ring;
mod touch;
use touch::knob_gesture;
use touch::swipe;
mod knob_handle;
mod knob_view;

use std::sync::Arc;
use std::time::Instant;

use gpui::{Bounds, Pixels, RenderImage};
use gradient::{Backing, Texture};
use ui::Motion;

use face_cache::FaceCache;
use knob_gesture::KnobGesture;
use swipe::Swipe;
use tick_ring::TickRing;

const TRANSLUCENT_SIDE: f32 = 78.0;
const OPAQUE_SIDE: f32 = 65.0;

#[derive(Debug)]
pub(crate) struct TextureKnob {
    gesture: KnobGesture,
    swallows_click: bool,
    swipe: Swipe,
    faces: FaceCache,
    ring: TickRing,
    bounds: Bounds<Pixels>,
}

impl TextureKnob {
    pub(crate) fn resting(texture: Texture) -> Self {
        Self {
            gesture: KnobGesture::default(),
            swallows_click: false,
            swipe: Swipe::default(),
            faces: FaceCache::default(),
            ring: TickRing::resting(texture.value()),
            bounds: Bounds::default(),
        }
    }

    pub(crate) fn swallow_click(&mut self) {
        self.swallows_click = true;
    }

    pub(crate) fn swallows_click(&self) -> bool {
        self.swallows_click
    }

    pub(crate) fn is_held(&self) -> bool {
        self.gesture == KnobGesture::Turning
    }

    pub(crate) fn follow(
        &mut self,
        texture: Texture,
        clock: (Instant, Motion),
    ) {
        self.ring.follow(texture.value(), clock);
    }

    pub(crate) fn is_running(
        &self,
        clock: (Instant, Motion),
    ) -> bool {
        self.ring.is_running(clock)
    }

    pub(crate) fn drawn(&self) -> impl Iterator<Item = Arc<RenderImage>> {
        self.faces.drawn()
    }
}

fn knob_side(backing: Backing) -> f32 {
    match backing {
        Backing::Translucent => TRANSLUCENT_SIDE,
        Backing::Opaque => OPAQUE_SIDE,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, Pixels, Point, TestAppContext, point, px};
    use gradient::{SpaceTheme, TextureKind};

    use crate::test_support::{Opened, open};

    fn rim(
        editor: &mut Opened<'_>,
        step: u8,
    ) -> Point<Pixels> {
        let knob = editor.window.debug_bounds("theme-knob").expect("a knob");
        let angle = (f32::from(step) * 22.5 - 90.0).to_radians();
        let reach = f32::from(knob.size.width) / 2.0;
        knob.center() + point(px(angle.cos() * reach), px(angle.sin() * reach))
    }

    fn texture(editor: &Opened<'_>) -> (TextureKind, f64) {
        let texture = editor.theme().texture();
        (texture.kind(), texture.value())
    }

    #[gpui::test]
    fn a_click_cycles_and_ticks(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        editor.click("theme-knob");
        assert_eq!(texture(&editor), (TextureKind::Sand, 0.625), "cycled");
        assert_eq!(editor.ticks(), 1, "ticked");
    }

    #[gpui::test]
    fn dragging_the_handle_ticks_once_per_notch(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let (top, right) = (rim(&mut editor, 0), rim(&mut editor, 4));
        editor.press(top, MouseButton::Left);
        editor.drag_to(right);
        editor.drag_to(right + point(px(0.0), px(1.0)));
        assert_eq!(texture(&editor), (TextureKind::Grain, 0.25), "turned");
        assert_eq!(editor.ticks(), 1, "one notch, one tick");
    }

    #[gpui::test]
    fn a_drag_release_does_not_cycle(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        let (top, right) = (rim(&mut editor, 0), rim(&mut editor, 4));
        let middle = editor.center("theme-knob");
        editor.press(top, MouseButton::Left);
        editor.drag_to(right);
        editor.release(middle, MouseButton::Left);
        assert_eq!(texture(&editor), (TextureKind::Grain, 0.25), "kept");
    }

    #[test]
    fn a_see_through_window_has_the_larger_knob() {
        use gradient::Backing;

        assert!((super::knob_side(Backing::Translucent) - 78.0).abs() < 0.1);
        assert!((super::knob_side(Backing::Opaque) - 65.0).abs() < 0.1);
    }
}
