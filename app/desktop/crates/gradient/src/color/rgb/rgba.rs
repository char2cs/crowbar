use crate::color::rgb::{CHANNELS, combine};

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Rgba {
    channels: [f64; CHANNELS],
    alpha: f64,
}

impl Rgba {
    pub const fn new(
        channels: [f64; CHANNELS],
        alpha: f64,
    ) -> Self {
        Self { channels, alpha }
    }

    pub fn channels(self) -> [f64; CHANNELS] {
        self.channels
    }

    pub fn alpha(self) -> f64 {
        self.alpha
    }

    pub(crate) fn toward(
        self,
        other: Self,
        share: f64,
    ) -> Self {
        let alpha = self.alpha + (other.alpha - self.alpha) * share;
        let channels = combine(self.channels, other.channels, |from, to| {
            let (from, to) = (from * self.alpha, to * other.alpha);
            straight(from + (to - from) * share, alpha)
        });
        Self::new(channels, alpha)
    }

    pub(crate) fn over(
        self,
        below: Self,
    ) -> Self {
        let kept = below.alpha * (1.0 - self.alpha);
        let alpha = self.alpha + kept;
        let channels = combine(self.channels, below.channels, |top, bottom| {
            straight(top * self.alpha + bottom * kept, alpha)
        });
        Self::new(channels, alpha)
    }
}

fn straight(
    premultiplied: f64,
    alpha: f64,
) -> f64 {
    if alpha > 0.0 {
        return premultiplied / alpha;
    }
    0.0
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::near;

    #[test]
    fn colours_mix_and_stack_premultiplied() {
        let red = Rgba::new([255.0, 0.0, 0.0], 1.0);
        let clear = Rgba::new([0.0, 0.0, 255.0], 0.0);
        assert!(
            near(red.toward(clear, 0.5), [255.0, 0.0, 0.0], 0.5),
            "toward clear"
        );
        let half = Rgba::new([0.0, 0.0, 255.0], 0.5);
        assert!(
            near(half.over(red), [127.5, 0.0, 127.5], 1.0),
            "over opaque"
        );
        assert!(near(half.over(clear), [0.0, 0.0, 255.0], 0.5), "over clear");
        assert!(near(clear.over(clear), [0.0, 0.0, 0.0], 0.0), "nothing");
    }

    #[test]
    fn it_keeps_its_channels_and_alpha() {
        let color = Rgba::new([229.63, 255.0, 37.03], 0.25);
        assert!(
            color
                .channels()
                .iter()
                .zip([229.63, 255.0, 37.03])
                .all(|(a, b)| (a - b).abs() < 1e-9),
            "{color:?}"
        );
        assert!((color.alpha() - 0.25).abs() < 1e-9, "{color:?}");
    }
}
