const MIDDLE: f32 = 27.3;
const REST: f32 = 27.395;
const PEAK: f32 = -8.503;
const TROUGH: f32 = 63.293;
pub(super) const FLAT: f32 = 0.001;
const FULL: f32 = 0.999;
pub(super) const SPAN: [f32; 2] = [51.373, 367.037];
const POINTS: usize = 3;
const LINE: [f32; POINTS] = [156.594, 261.816, 367.037];
const HALF_WAVES: &[[f32; POINTS]] = &[
    [60.14, 68.906, 77.671],
    [86.438, 95.205, 103.971],
    [112.738, 121.504, 130.271],
    [139.037, 147.803, 156.57],
    [165.335, 174.101, 182.868],
    [191.634, 200.4, 209.167],
    [217.933, 226.7, 235.467],
    [244.233, 252.999, 261.765],
    [270.531, 279.297, 288.064],
    [296.83, 305.596, 314.363],
    [323.204, 331.97, 340.737],
    [349.503, 358.27, 367.037],
];

pub(super) type Curve = [[f32; 2]; POINTS];

#[derive(Debug, Clone, PartialEq)]
pub(super) struct WavePath {
    pub(super) start: [f32; 2],
    pub(super) curves: Vec<Curve>,
}

pub(super) fn wave(progress: f32) -> WavePath {
    if progress <= FLAT {
        return line();
    }
    let height = Some(progress).filter(|&shown| shown < FULL).unwrap_or(1.0);
    let raised = |y: f32| MIDDLE + (y - MIDDLE) * height;
    let crests = [PEAK, TROUGH].into_iter().cycle();
    let curves = HALF_WAVES.iter().zip(crests).map(|(&[a, b, end], crest)| {
        let bend = raised(crest);
        [[a, bend], [b, bend], [end, raised(REST)]]
    });
    WavePath {
        start: [SPAN[0], raised(REST)],
        curves: curves.collect(),
    }
}

fn line() -> WavePath {
    WavePath {
        start: [SPAN[0], REST],
        curves: vec![LINE.map(|x| [x, REST])],
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn half_way_every_height_is_half_way_from_the_middle() {
        let path = wave(0.5);
        let [first, ..] = path.curves.first().copied().expect("a curve");
        let [.., second, end] = path.curves.first().copied().expect("a curve");
        let near = |found: f32, wanted: f32| (found - wanted).abs() < 1e-4;
        assert!(near(path.start[1], 27.3475), "start {:?}", path.start);
        assert!(near(first[1], 9.3985), "first control {first:?}");
        assert!(near(second[1], 9.3985), "second control {second:?}");
        assert!(near(end[1], 27.3475), "end {end:?}");
    }

    #[test]
    fn the_ends_are_zens_line_and_sine() {
        const CASES: &[(f32, usize, f32)] = &[
            (0.0, 1, 27.395),
            (0.001, 1, 27.395),
            (0.999, 12, -8.503),
            (1.0, 12, -8.503),
        ];
        for &(progress, curves, bend) in CASES {
            let path = wave(progress);
            let first = path.curves.first().map(|curve| curve[0][1]);
            assert_eq!(path.curves.len(), curves, "{progress}");
            assert!(
                first.is_some_and(|y| (y - bend).abs() < 1e-4),
                "{progress}: {first:?}"
            );
            let end = path.curves.last().map(|curve| curve[2][0]);
            assert_eq!(end, Some(SPAN[1]), "{progress}");
        }
    }
}
