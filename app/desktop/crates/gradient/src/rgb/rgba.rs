use crate::rgb::CHANNELS;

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
}

#[cfg(test)]
mod tests {
    use super::*;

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
