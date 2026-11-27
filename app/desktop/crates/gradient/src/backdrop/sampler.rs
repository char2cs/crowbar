use crate::backdrop::Fill;
use crate::backdrop::axis::Axis;
use crate::rgb::{CHANNELS, Rgba, byte};

const CLEAR: Rgba = Rgba::new([0.0; CHANNELS], 0.0);

#[derive(Debug, Clone, Copy)]
pub(crate) struct Sampler<'a> {
    fill: &'a Fill,
    axis: Axis,
    column: f64,
    height: f64,
}

impl<'a> Sampler<'a> {
    pub(crate) fn new(
        fill: &'a Fill,
        size: [f64; 2],
    ) -> Self {
        let (axis, strips) = match fill {
            Fill::Solid(_) => (Axis::diagonal(size), 0),
            Fill::Custom(_) => (Axis::tilted(size), 0),
            Fill::Blend { overlay, .. } => (Axis::diagonal(size), overlay.len()),
        };
        let [width, height] = size;
        Self {
            fill,
            axis,
            column: (width / count(strips)).ceil(),
            height,
        }
    }

    pub(crate) fn at(
        &self,
        at: [f64; 2],
    ) -> Rgba {
        match self.fill {
            Fill::Solid(color) => *color,
            Fill::Custom(stops) => ramp(stops, self.axis.fraction(at)),
            Fill::Blend { base, overlay } => {
                let under = ramp(base, self.axis.fraction(at));
                let [x, y] = at;
                let across = usize::from(byte((x / self.column).floor()));
                let strip = across.min(overlay.len().saturating_sub(1));
                let over = overlay.get(strip).map(|stops| ramp(stops, y / self.height));
                over.map_or(under, |color| color.over(under))
            },
        }
    }
}

fn ramp(
    stops: &[Rgba],
    fraction: f64,
) -> Rgba {
    let steps = count(stops.len().saturating_sub(1));
    let position = (fraction * steps).clamp(0.0, steps);
    let pairs = stops.iter().zip(stops.iter().skip(1)).zip(0_u32..);
    let mut shares = pairs.map(|(pair, step)| (pair, position - f64::from(step)));
    match shares.find(|&(_, share)| share <= 1.0) {
        Some(((from, to), share)) => from.toward(*to, share),
        None => stops.last().copied().unwrap_or(CLEAR),
    }
}

fn count(length: usize) -> f64 {
    f64::from(u32::try_from(length).unwrap_or(u32::MAX))
}

#[cfg(test)]
mod tests {
    use super::*;

    type Column = (f64, f64, u8);

    fn numbered() -> Fill {
        let flat = |red: u8| vec![Rgba::new([f64::from(red), 0.0, 0.0], 1.0); 2];
        Fill::Blend {
            base: vec![CLEAR; 2],
            overlay: (0..64).map(flat).collect(),
        }
    }

    #[test]
    fn each_strip_covers_one_whole_pixel_column() {
        const CASES: &[Column] = &[
            (640.0, -5.0, 0),
            (640.0, 9.999, 0),
            (640.0, 10.0, 1),
            (640.0, 639.0, 63),
            (640.0, 9000.0, 63),
            (650.0, 10.5, 0),
            (650.0, 11.0, 1),
        ];
        let fill = numbered();
        for &(width, x, strip) in CASES {
            let [red, ..] = Sampler::new(&fill, [width, 400.0]).at([x, 0.0]).channels();
            assert!(
                (red - f64::from(strip)).abs() < 1e-9,
                "{x} of {width}: {red}"
            );
        }
    }
}
