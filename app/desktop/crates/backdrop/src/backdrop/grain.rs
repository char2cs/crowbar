use std::sync::Arc;
use std::time::{Duration, Instant};

use gpui::{Bounds, Corners, Pixels, Point, RenderImage, Window, point, px, size};
use gradient::{Texture, TextureKind, Tile};
use ui::{CubicBezier, Glide, Motion};

use crate::backdrop::pixels::{image_of, single_of};
use ui::single_precision;

const SPAN: Duration = Duration::from_millis(200);
const CURVE: CubicBezier = CubicBezier::new(0.42, 0.0, 0.58, 1.0);

type Key = (TextureKind, f32);
type Decoded = (Key, Option<Arc<RenderImage>>);

const BLOCK: u16 = 3;
const PIXEL: usize = 4;

#[derive(Debug, Default)]
pub(super) struct Grain {
    kind: TextureKind,
    opacity: Option<Glide>,
    pub(super) tiles: Vec<Decoded>,
}

impl Grain {
    pub(super) fn snap(
        &mut self,
        texture: Texture,
    ) -> bool {
        let opacity = single_precision(texture.opacity());
        let kind = self.kind_for(texture);
        let kept = self.opacity.map(|glide| glide.target());
        let changed = kind != self.kind || kept != Some(opacity);
        self.kind = kind;
        self.opacity = Some(Glide::resting(opacity, SPAN, CURVE));
        changed
    }

    fn kind_for(
        &self,
        texture: Texture,
    ) -> TextureKind {
        match texture.kind() {
            TextureKind::None => self.kind,
            kind => kind,
        }
    }

    pub(super) fn show(
        &mut self,
        texture: Texture,
        (now, motion): (Instant, Motion),
    ) -> bool {
        let kind = self.kind_for(texture);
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
        shape: (Bounds<Pixels>, Corners<Pixels>),
        window: &mut Window,
    ) {
        let (bounds, corners) = shape;
        let scale = window.scale_factor();
        let Some(image) = self.cache_tile((self.kind, scale)) else {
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
        let mut places = steps(bounds.top(), bounds.bottom())
            .flat_map(|y| steps(bounds.left(), bounds.right()).map(move |x| point(x, y)));
        let painted = places.try_for_each(|place| {
            let tile = Bounds::new(place, size(side, side));
            let image = Arc::clone(&image);
            window.paint_image(
                bounds,
                tile,
                rounded((bounds, corners), tile),
                image,
                0,
                false,
            )
        });
        if let Err(error) = painted {
            tracing::warn!(%error, "the space's texture could not be painted");
        }
    }

    fn cache_tile(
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

fn rounded(
    (bounds, corners): (Bounds<Pixels>, Corners<Pixels>),
    tile: Bounds<Pixels>,
) -> Corners<Pixels> {
    let seen = tile.intersect(&bounds);
    Corners {
        top_left: kept(corners.top_left, (seen.origin, bounds.origin)),
        top_right: kept(corners.top_right, (seen.top_right(), bounds.top_right())),
        bottom_right: kept(
            corners.bottom_right,
            (seen.bottom_right(), bounds.bottom_right()),
        ),
        bottom_left: kept(
            corners.bottom_left,
            (seen.bottom_left(), bounds.bottom_left()),
        ),
    }
}

fn kept(
    radius: Pixels,
    (tile, whole): (Point<Pixels>, Point<Pixels>),
) -> Pixels {
    if tile != whole {
        return Pixels::ZERO;
    }
    radius
}

fn decoded((kind, scale): Key) -> Option<Arc<RenderImage>> {
    let tile = kind
        .tile(scale)
        .inspect_err(|error| tracing::warn!(%error, "a texture could not be decoded"))
        .ok()??;
    let sides = [tile.width(), tile.height()].map(|side| side * u32::from(BLOCK));
    image_of(sides, block_of(&tile))
}

fn block_of(tile: &Tile) -> Vec<u8> {
    let rows = usize::try_from(tile.width()).map_or(0, |width| width * PIXEL);
    let across = tile.bgra().chunks_exact(rows.max(PIXEL));
    let widened: Vec<u8> = across.flat_map(|row| row.repeat(BLOCK.into())).collect();
    widened.repeat(BLOCK.into())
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
    fn a_tile_is_painted_in_blocks_of_nine() {
        let key = (TextureKind::Sand, 1.0);
        let tile = key.0.tile(key.1).expect("readable").expect("a tile");
        let block = Grain::default().cache_tile(key).expect("a block");
        let sides = block.size(0).map(u32::from);
        assert_eq!((sides.width, sides.height), (300, 300));
        let bytes = block.as_bytes(0).expect("a frame");
        let width = 300 * PIXEL;
        let at = |x: usize, y: usize| &bytes[y * width + x * PIXEL..][..PIXEL];
        for (x, y) in [(0, 0), (7, 3), (99, 99)] {
            let from = (y * 100 + x) * PIXEL;
            let source = &tile.bgra()[from..from + PIXEL];
            assert_eq!(at(x, y), source, "{x} {y}");
            assert_eq!(at(x + 200, y + 100), source, "repeated {x} {y}");
        }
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
        let [first, again, ..] = keys.map(|key| grain.cache_tile(key).expect("a tile"));
        assert!(Arc::ptr_eq(&first, &again), "kept");
        assert_eq!(grain.tiles.len(), 3);
    }

    #[test]
    fn only_the_tiles_in_the_corners_are_rounded() {
        let square =
            |x: f32, y: f32, side: f32| Bounds::new(point(px(x), px(y)), size(px(side), px(side)));
        let whole = square(0.0, 0.0, 100.0);
        let round = Corners::all(px(8.0));
        let cases = [
            ((0.0, 0.0), [8.0, 0.0, 0.0, 0.0]),
            ((60.0, 0.0), [0.0, 8.0, 0.0, 0.0]),
            ((60.0, 60.0), [0.0, 0.0, 8.0, 0.0]),
            ((0.0, 60.0), [0.0, 0.0, 0.0, 8.0]),
            ((30.0, 30.0), [0.0; 4]),
        ];
        for ((x, y), want) in cases {
            let tile = rounded((whole, round), square(x, y, 60.0));
            let radii = [
                tile.top_left,
                tile.top_right,
                tile.bottom_right,
                tile.bottom_left,
            ];
            assert_eq!(radii, want.map(px), "{x} {y}");
        }
    }
}
