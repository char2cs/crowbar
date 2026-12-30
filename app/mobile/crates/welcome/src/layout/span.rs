#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Span(pub(crate) f32, pub(crate) f32);

impl Span {
    pub(crate) fn of(
        self,
        whole: f32,
    ) -> f32 {
        let Self(share, points) = self;
        share.mul_add(whole, points)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_is_a_share_of_the_whole_and_some_points() {
        const CASES: [(Span, f32); 3] = [
            (Span(0.0, 28.0), 28.0),
            (Span(1.0, -56.0), 344.0),
            (Span(0.5, 14.0), 214.0),
        ];
        for (span, wanted) in CASES {
            assert!((span.of(400.0) - wanted).abs() < f32::EPSILON, "{span:?}");
        }
    }
}
