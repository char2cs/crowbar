use std::sync::Arc;
use std::time::{Duration, Instant};

use gpui::{Bounds, Corners, Pixels, RenderImage, Window, point, px, size};
use gradient::{Texture, TextureKind};
use ui::{CubicBezier, Glide, Motion};

use crate::panes::content::single_precision::single_precision;
use crate::shell::window::backdrop::{image_of, single_of};

const SPAN: Duration = Duration::from_millis(200);
const CURVE: CubicBezier = CubicBezier::new(0.42, 0.0, 0.58, 1.0);

type Key = (TextureKind, f32);
type Decoded = (Key, Option<Arc<RenderImage>>);

#[derive(Default)]
pub(super) struct Grain {
    kind: TextureKind,
    opacity: Option<Glide>,
    pub(super) tiles: Vec<Decoded>,
}

impl Grain {
    pub(super) fn show(
        &mut self,
        texture: Texture,
        (now, motion): (Instant, Motion),
    ) -> bool {
        let kind = match texture.kind() {
            TextureKind::None => self.kind,
            kind => kind,
        };
        let opacity = single_precision(texture.opacity());
        let kept = self.opacity.map(|glide| glide.target());
        let changed = kind != self.kind || kept != Some(opacity);
        self.kind = kind;
        match &mut self.opacity {
            Some(glide) => glide.go_to(opacity, now, motion),
            None => self.opacity = Some(Glide::resting(opacity, SPAN, CURVE)),
        }
        changed
    }

    pub(super) fn opacity(
        &self,
        now: Instant,
        motion: Motion,
    ) -> f32 {
        self.opacity.map_or(0.0, |glide| glide.value(now, motion))
    }

    pub(super) fn is_gliding(
        &self,
        now: Instant,
        motion: Motion,
    ) -> bool {
        self.opacity
            .is_some_and(|glide| glide.is_running(now, motion))
    }

    pub(super) fn paint(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        let scale = window.scale_factor();
        let Some(image) = self.tile((self.kind, scale)) else {
            return;
        };
        let side = px(single_of(u32::from(image.size(0).width)) / scale);
        if side <= px(0.0) {
            return;
        }
        let steps = move |from: Pixels, to: Pixels| {
            let starts = std::iter::successors(Some(from), move |at| Some(*at + side));
            starts.take_while(move |at| *at < to)
        };
        let mut corners = steps(bounds.top(), bounds.bottom())
            .flat_map(|y| steps(bounds.left(), bounds.right()).map(move |x| point(x, y)));
        let painted = corners.try_for_each(|corner| {
            let tile = Bounds::new(corner, size(side, side));
            let image = Arc::clone(&image);
            window.paint_image(bounds, tile, Corners::default(), image, 0, false)
        });
        if let Err(error) = painted {
            tracing::warn!(%error, "the space's texture could not be painted");
        }
    }

    fn tile(
        &mut self,
        key: Key,
    ) -> Option<Arc<RenderImage>> {
        if let Some((_, image)) = self.tiles.iter().find(|(kept, _)| *kept == key) {
            return image.clone();
        }
        let image = decoded(key);
        self.tiles.push((key, image.clone()));
        image
    }
}

fn decoded((kind, scale): Key) -> Option<Arc<RenderImage>> {
    let tile = kind
        .tile(scale)
        .inspect_err(|error| tracing::warn!(%error, "a texture could not be decoded"))
        .ok()??;
    image_of([tile.width(), tile.height()], tile.bgra())
}

#[cfg(test)]
mod tests {
    use gradient::Turn;

    use super::*;

    type Frame = (u64, f32, bool);

    const GRAIN_STEP_FOUR: f32 = 0.175;

    fn grainy() -> Texture {
        let mut texture = Texture::default();
        texture.turn_to(1.0, 0.0);
        texture
    }

    fn after(
        start: Instant,
        millis: u64,
    ) -> Instant {
        start + Duration::from_millis(millis)
    }

    #[test]
    fn the_first_texture_snaps_and_later_changes_glide() {
        const FRAMES: &[Frame] = &[
            (0, GRAIN_STEP_FOUR, true),
            (100, GRAIN_STEP_FOUR / 2.0, true),
            (200, 0.0, false),
        ];
        let (start, motion) = (Instant::now(), Motion::default());
        let mut grain = Grain::default();
        assert!(grain.show(grainy(), (start, motion)), "a change");
        assert!(!grain.is_gliding(start, motion), "snapped");
        assert!(!grain.show(grainy(), (start, motion)), "the same again");
        assert!(grain.show(Texture::default(), (start, motion)), "fading");
        for &(millis, opacity, gliding) in FRAMES {
            let now = after(start, millis);
            let found = grain.opacity(now, motion);
            assert!((found - opacity).abs() < 1e-3, "{millis}: {found}");
            assert_eq!(grain.is_gliding(now, motion), gliding, "{millis}");
        }
    }

    #[test]
    fn reduced_motion_snaps() {
        let (start, motion) = (Instant::now(), Motion::reduced());
        let mut grain = Grain::default();
        grain.show(Texture::default(), (start, motion));
        grain.show(grainy(), (start, motion));
        let found = grain.opacity(after(start, 1), motion);
        assert!((found - GRAIN_STEP_FOUR).abs() < 1e-6, "{found}");
    }

    #[test]
    fn no_texture_keeps_the_kind_it_fades_from() {
        let (start, motion) = (Instant::now(), Motion::default());
        let mut sand = grainy();
        sand.cycle(Turn::Next);
        let mut none = sand;
        (0..3).for_each(|_| none.cycle(Turn::Next));
        assert_eq!(none.kind(), TextureKind::None, "cycled round");
        let mut grain = Grain::default();
        grain.show(sand, (start, motion));
        grain.show(none, (start, motion));
        assert_eq!(grain.kind, TextureKind::Sand);
    }

    #[test]
    fn a_tile_is_decoded_once_for_each_kind_and_scale() {
        let mut grain = Grain::default();
        let keys = [
            (TextureKind::Grain, 2.0),
            (TextureKind::Grain, 2.0),
            (TextureKind::Grain, 1.0),
            (TextureKind::Sand, 1.0),
        ];
        let [first, again, ..] = keys.map(|key| grain.tile(key).expect("a tile"));
        assert!(Arc::ptr_eq(&first, &again), "kept");
        assert_eq!(grain.tiles.len(), 3);
    }
}
