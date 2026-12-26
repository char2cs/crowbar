use crate::color::rgb::{CHANNELS, Rgb, Rgba, combine, mix_linear_exact, mix_oklab};
use crate::gradient::paint::Paint;

pub(crate) const LAST_STOP: u16 = 11;
const STRIPS: u16 = 64;
const BASE_END: f64 = 0.75;
const MAX_ALPHA: f64 = 0.9;
const REFERENCE_ASPECT: f64 = 16.0 / 10.0;
const BYTE_SCALE: f64 = 255.0;
const CLEAR: Rgba = Rgba::new([0.0; CHANNELS], 0.0);

pub(crate) fn base_share(along: f64) -> f64 {
    (along / BASE_END).clamp(0.0, 1.0)
}

pub(crate) fn strips(
    paint: Paint,
    colors: [Rgb; CHANNELS],
) -> Vec<Vec<Rgba>> {
    let centres = (0..STRIPS).map(|strip| (f64::from(strip) + 0.5) / f64::from(STRIPS));
    centres
        .map(|across| column(paint, colors, across))
        .collect()
}

fn column(
    paint: Paint,
    colors: [Rgb; CHANNELS],
    across: f64,
) -> Vec<Rgba> {
    let depths = (1..=LAST_STOP).map(|stop| f64::from(stop) / f64::from(LAST_STOP));
    let solved = depths.map(|down| solve(paint, colors, [across, down]));
    std::iter::once(CLEAR).chain(solved).collect()
}

fn solve(
    paint: Paint,
    colors: [Rgb; CHANNELS],
    at: [f64; 2],
) -> Rgba {
    let ([first, second, third], [across, down]) = (colors, at);
    let base = mix_oklab(first, second, base_mix_at(across, down));
    let ceiling = down * MAX_ALPHA;
    let under = paint.exact(base);
    let target = paint.exact(mix_linear_exact(base, third.exact(), ceiling));
    let required = under.into_iter().zip(target).map(needed);
    let alpha = required.fold(ceiling, f64::max).min(1.0);
    let color = combine(under, target, |under, target| {
        ((target - under * (1.0 - alpha)) / alpha).clamp(0.0, BYTE_SCALE)
    });
    Rgba::new(color, paint.veiled(alpha))
}

fn needed((under, target): (f64, f64)) -> f64 {
    if target < under && under > 0.0 {
        return (under - target) / under;
    }
    if target > under && under < BYTE_SCALE {
        return (target - under) / (BYTE_SCALE - under);
    }
    0.0
}

fn base_mix_at(
    across: f64,
    down: f64,
) -> f64 {
    let tan = 1.0 / REFERENCE_ASPECT;
    let (wide, tall) = (f64::min(1.0, 1.0 / tan), f64::min(1.0, tan));
    let (left, top) = (0.5 - wide / 2.0, 0.5 - tall / 2.0);
    let along = ((across - left) * wide + (down - top) * tall) / (wide * wide + tall * tall);
    base_share(along.clamp(0.0, 1.0))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::paint::backdrop::{Backing, Conditions, Scheme};

    type Case = (usize, usize, [f64; 3], f64);

    const LIGHT: &[Case] = &[
        (0, 1, [229.63, 255.0, 37.03], 0.1438),
        (0, 5, [156.74, 255.0, 83.02], 0.2689),
        (0, 11, [70.67, 255.0, 76.4], 0.4262),
        (32, 1, [140.63, 255.0, 134.76], 0.0761),
        (32, 5, [92.27, 255.0, 139.76], 0.2601),
        (32, 11, [37.7, 255.0, 104.36], 0.4316),
    ];

    const DARK: &[Case] = &[
        (63, 1, [30.26, 255.0, 168.1], 0.1845),
        (63, 5, [2.28, 255.0, 148.58], 0.5967),
        (63, 11, [2.28, 240.32, 64.41], 0.9),
    ];

    fn assert_strips(
        conditions: Conditions,
        opacity: f64,
        cases: &[Case],
    ) {
        let paint = Paint::of(conditions, opacity);
        let (red, blue) = (Rgb::new(255, 0, 0), Rgb::new(0, 0, 255));
        let strips = strips(paint, [red, blue, Rgb::new(0, 255, 0)]);
        assert_eq!(strips.len(), 64, "strips");
        assert!(strips.iter().all(|stops| stops.len() == 12), "stops");
        assert!(
            strips.iter().all(|stops| stops[0].alpha() == 0.0),
            "clear tops"
        );
        for &(strip, stop, channels, alpha) in cases {
            let color = strips[strip][stop];
            let off = color
                .channels()
                .into_iter()
                .zip(channels)
                .any(|(a, b)| (a - b).abs() > 0.01);
            assert!(!off, "strip {strip} stop {stop}: {color:?}");
            assert!(
                (color.alpha() - alpha).abs() < 0.0001,
                "strip {strip} stop {stop}: {color:?}"
            );
        }
    }

    #[test]
    fn each_strip_solves_the_third_colour_over_the_base() {
        assert_strips(
            Conditions::new(Scheme::Light, Backing::Translucent),
            0.5,
            LIGHT,
        );
        assert_strips(Conditions::new(Scheme::Dark, Backing::Opaque), 0.8, DARK);
    }
}
