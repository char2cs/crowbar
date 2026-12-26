#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Snapshot {
    pub width: u32,
    pub height: u32,
    pub bgra: Vec<u8>,
}

const BYTES_PER_PIXEL: usize = 4;
const OPAQUE: u16 = 255;

fn unpremultiply(pixel: &mut [u8; BYTES_PER_PIXEL]) {
    let [blue, green, red, alpha] = pixel;
    let alpha = u16::from(*alpha);
    if alpha == 0 || alpha == OPAQUE {
        return;
    }
    for channel in [blue, green, red] {
        let straight = (u16::from(*channel) * OPAQUE + alpha / 2) / alpha;
        *channel = u8::try_from(straight.min(OPAQUE)).unwrap_or(u8::MAX);
    }
}

impl Snapshot {
    #[must_use]
    pub fn new(
        (width, height): (u32, u32),
        bgra: Vec<u8>,
    ) -> Option<Self> {
        let pixels = usize::try_from(u64::from(width) * u64::from(height)).ok()?;
        (Some(bgra.len()) == pixels.checked_mul(BYTES_PER_PIXEL)).then_some(Self {
            width,
            height,
            bgra,
        })
    }

    #[must_use]
    pub fn premultiplied(
        size: (u32, u32),
        mut bgra: Vec<u8>,
    ) -> Option<Self> {
        bgra.as_chunks_mut::<BYTES_PER_PIXEL>()
            .0
            .iter_mut()
            .for_each(unpremultiply);
        Self::new(size, bgra)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_snapshot_needs_exactly_four_bytes_per_pixel() {
        assert!(Snapshot::new((2, 1), vec![0; 8]).is_some(), "exact");
        assert!(Snapshot::new((2, 1), vec![0; 7]).is_none(), "short");
        assert!(Snapshot::new((2, 1), vec![0; 12]).is_none(), "long");
    }

    #[test]
    fn premultiplied_pixels_are_kept_with_straight_alpha() {
        let cases = [
            ("opaque", [10, 20, 30, 255], [10, 20, 30, 255]),
            ("clear", [0, 0, 0, 0], [0, 0, 0, 0]),
            ("half", [64, 0, 128, 128], [128, 0, 255, 128]),
            ("rounded", [1, 2, 3, 3], [85, 170, 255, 3]),
        ];
        for (name, given, straight) in cases {
            let shot = Snapshot::premultiplied((1, 1), given.to_vec());
            assert_eq!(
                shot.map(|shot| shot.bgra),
                Some(straight.to_vec()),
                "{name}"
            );
        }
    }
}
