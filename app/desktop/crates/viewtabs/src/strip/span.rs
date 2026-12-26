#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub(crate) struct Span {
    pub x: f32,
    pub width: f32,
}

impl Span {
    #[must_use]
    pub(crate) fn end(self) -> f32 {
        self.x + self.width
    }

    #[must_use]
    pub(crate) fn on_device_pixels(
        self,
        scale: f32,
    ) -> Self {
        let snap = |edge: f32| (edge * scale).round() / scale;
        let x = snap(self.x);
        Self {
            x,
            width: snap(self.end()) - x,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn end_follows_from_x_and_width() {
        let span = Span {
            x: 10.0,
            width: 40.0,
        };
        assert_eq!(span.end(), 50.0, "right edge");
    }

    #[test]
    fn spans_laid_end_to_end_stay_so_on_whole_device_pixels() {
        for scale in [1.0, 1.25, 2.0] {
            let laid =
                [0.0, 113.3, 226.6].map(|x| Span { x, width: 113.3 }.on_device_pixels(scale));
            let [first, second, third] = laid;
            assert_eq!(first.end(), second.x, "at {scale}");
            assert_eq!(second.end(), third.x, "at {scale}");
            let end = third.end() * scale;
            assert_eq!(end, (339.9 * scale).round(), "at {scale}");
        }
    }
}
