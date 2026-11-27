use crate::foundation::motion::easing::Easing;

pub const SPRING: Easing = Easing::Stops(&[
    (0.0, 0.0),
    (0.1, 0.189),
    (0.2, 0.497),
    (0.3, 0.743),
    (0.4, 0.895),
    (0.5, 0.971),
    (0.6, 1.002),
    (0.73, 1.011),
    (1.0, 1.0),
]);

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_spring_follows_zens_stops() {
        const CASES: &[(f32, f32)] = &[
            (0.0, 0.0),
            (0.1, 0.189),
            (0.15, 0.343),
            (0.5, 0.971),
            (0.73, 1.011),
            (0.865, 1.0055),
            (1.0, 1.0),
        ];
        for &(t, expected) in CASES {
            let eased = SPRING.ease(t);
            assert!((eased - expected).abs() < 1e-5, "at {t}: {eased}");
        }
    }
}
