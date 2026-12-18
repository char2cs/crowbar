use std::f32::consts::SQRT_2;
use std::sync::Arc;

use gpui::{App, RenderImage, Rgba, Window};
use gradient::{Preset, Rgb, pages};

use crate::palette::look::{color_of, device_side, square};

const FADE_END: f32 = 0.6;
const COLORS: usize = 3;
const NEIGHBOURS: usize = 1;

#[derive(Debug, Default)]
pub(super) struct SwatchArt {
    side: u16,
    images: Vec<Option<Arc<RenderImage>>>,
}

impl SwatchArt {
    pub(super) fn refresh(
        &mut self,
        (logical, page): (f32, usize),
        (window, cx): (&mut Window, &mut App),
    ) {
        let side = device_side(logical, window.scale_factor());
        if side != self.side {
            self.drawn()
                .for_each(|stale| cx.drop_image(stale, Some(&mut *window)));
            self.side = side;
            self.images = vec![None; pages().iter().flatten().count()];
        }
        self.draw_around(page);
    }

    fn draw_around(
        &mut self,
        page: usize,
    ) {
        let presets = pages().iter().enumerate().flat_map(|(number, presets)| {
            let near = number.abs_diff(page) <= NEIGHBOURS;
            presets.iter().map(move |&preset| (near, preset))
        });
        let side = self.side;
        presets
            .zip(&mut self.images)
            .filter(|((near, _), image)| *near && image.is_none())
            .for_each(|((_, preset), image)| *image = art(preset, side));
    }

    pub(super) fn image(
        &self,
        index: usize,
    ) -> Option<Arc<RenderImage>> {
        self.images.get(index)?.clone()
    }

    pub(super) fn drawn(&self) -> impl Iterator<Item = Arc<RenderImage>> {
        let images: Vec<_> = self.images.iter().flatten().map(Arc::clone).collect();
        images.into_iter()
    }
}

fn art(
    preset: Preset,
    side: u16,
) -> Option<Arc<RenderImage>> {
    let &[first, second, third] = preset.swatch() else {
        return None;
    };
    let colors = [first, second, third];
    square(side, |at| blend(colors, at, f32::from(side)))
}

fn blend(
    colors: [Rgb; COLORS],
    at: [f32; 2],
    side: f32,
) -> Rgba {
    let ([first, second, third], [x, y]) = (colors, at);
    let glow = |from: f32| (1.0 - (x - from).hypot(y) / (side * SQRT_2)).clamp(0.0, 1.0);
    let rise = (1.0 - (side - y) / side / FADE_END).clamp(0.0, 1.0);
    let layers = [(third, rise), (second, glow(side)), (first, glow(0.0))];
    let stacked = layers
        .into_iter()
        .fold(Rgba::default(), |under, (color, alpha)| {
            let (top, rest) = (color_of(color), 1.0 - alpha);
            Rgba {
                r: top.r * alpha + under.r * rest,
                g: top.g * alpha + under.g * rest,
                b: top.b * alpha + under.b * rest,
                a: alpha + under.a * rest,
            }
        });
    let straight = |channel: f32| channel / stacked.a.max(f32::EPSILON);
    Rgba {
        r: straight(stacked.r),
        g: straight(stacked.g),
        b: straight(stacked.b),
        a: stacked.a,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_three_colour_preset_is_drawn() {
        const CASES: &[(usize, Option<i32>)] = &[(0, None), (1, Some(52)), (6, None)];
        for &(page, side) in CASES {
            let preset = pages()[page][0];
            let image = art(preset, 52);
            let width = image.map(|image| i32::from(image.size(0).width));
            assert_eq!(width, side, "page {page}");
        }
    }

    #[test]
    fn only_the_shown_page_and_its_neighbours_are_drawn() {
        let mut art = SwatchArt {
            side: 4,
            images: vec![None; pages().iter().flatten().count()],
        };
        let three = |reach: usize| {
            let presets = pages().iter().take(reach).flatten();
            presets.filter(|preset| preset.swatch().len() == 3).count()
        };
        for (page, reach) in [(0, 2), (1, 3), (2, 4)] {
            art.draw_around(page);
            assert_eq!(art.drawn().count(), three(reach), "page {page}");
        }
        assert!(three(4) > three(2), "later pages have gradients");
    }

    type Case = ([f32; 2], [f32; 3], f32);

    const CASES: &[Case] = &[
        ([13.0, 13.0], [241.0, 236.0, 228.0], 0.792),
        ([0.0, 0.0], [242.0, 234.0, 228.0], 1.0),
        ([26.0, 0.0], [239.0, 240.0, 228.0], 1.0),
        ([13.0, 26.0], [241.0, 232.0, 232.0], 1.0),
    ];

    #[test]
    fn a_three_colour_swatch_stacks_zens_gradients() {
        let colors = [[242, 234, 228], [238, 242, 228], [242, 228, 234]].map(Rgb::from);
        for &(at, rgb, alpha) in CASES {
            let found = blend(colors, at, 26.0);
            let channels = [found.r, found.g, found.b].map(|channel| (channel * 255.0).round());
            let near = channels
                .iter()
                .zip(rgb)
                .all(|(found, wanted)| (found - wanted).abs() < 0.5);
            assert!(near, "{at:?}: {channels:?}");
            assert!((found.a - alpha).abs() < 5e-4, "{at:?}: {}", found.a);
        }
    }
}
