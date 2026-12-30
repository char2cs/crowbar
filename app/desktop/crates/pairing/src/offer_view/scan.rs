use gpui::{Pixels, px};
use store::Offer;

const MARGIN_MODULES: usize = 4;
const TARGET_SIDE: f32 = 232.0;
const DARK: u8 = b'1';
const LIGHT: u8 = b'0';

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Scan {
    rows: Vec<String>,
}

impl Scan {
    pub(crate) fn of(offer: &Offer) -> Option<Self> {
        let side = offer.picture.len();
        let square = |row: &String| {
            row.len() == side && row.bytes().all(|module| module == DARK || module == LIGHT)
        };
        let drawable = side > 0 && offer.picture.iter().all(square);
        drawable.then(|| Self {
            rows: offer.picture.clone(),
        })
    }

    pub(crate) fn module(
        &self,
        scale: f32,
    ) -> Pixels {
        let device = (TARGET_SIDE * scale / count(self.rows.len() + 2 * MARGIN_MODULES)).floor();
        px(device.max(1.0) / scale)
    }

    pub(crate) fn side(
        &self,
        scale: f32,
    ) -> Pixels {
        self.module(scale) * count(self.rows.len() + 2 * MARGIN_MODULES)
    }

    pub(crate) fn margin(
        &self,
        scale: f32,
    ) -> Pixels {
        self.module(scale) * count(MARGIN_MODULES)
    }

    pub(crate) fn dark_runs(&self) -> Vec<(usize, usize, usize)> {
        let rows = self.rows.iter().enumerate();
        rows.flat_map(|(row, modules)| dark_in(modules).map(move |(at, long)| (at, row, long)))
            .collect()
    }
}

fn dark_in(row: &str) -> impl Iterator<Item = (usize, usize)> {
    let runs = row.as_bytes().chunk_by(|left, right| left == right);
    let placed = runs.scan(0, |column, run| {
        let at = *column;
        *column += run.len();
        Some((at, run))
    });
    placed
        .filter(|(_, run)| run.first() == Some(&DARK))
        .map(|(at, run)| (at, run.len()))
}

#[expect(
    clippy::cast_precision_loss,
    reason = "a code has at most 185 modules to a side"
)]
pub(crate) fn count(modules: usize) -> f32 {
    modules as f32
}

#[cfg(test)]
mod tests {
    use super::*;

    fn offered(picture: &[&str]) -> Offer {
        Offer {
            code: "482 913".to_owned(),
            until: "1:15 AM".to_owned(),
            addresses: Vec::new(),
            fingerprint: "SHA256:7c1e".to_owned(),
            picture: picture.iter().map(|row| (*row).to_owned()).collect(),
        }
    }

    #[test]
    fn only_a_square_of_dark_and_light_is_drawn() {
        let cases: [(&[&str], bool); 5] = [
            (&["10", "01"], true),
            (&[], false),
            (&["10"], false),
            (&["10", "0"], false),
            (&["1x", "01"], false),
        ];
        for (picture, drawn) in cases {
            assert_eq!(Scan::of(&offered(picture)).is_some(), drawn, "{picture:?}");
        }
    }

    #[test]
    fn dark_modules_next_to_each_other_are_one_run() {
        let scan = Scan::of(&offered(&["110", "101", "000"])).unwrap();
        assert_eq!(scan.dark_runs(), [(0, 0, 2), (0, 1, 1), (2, 1, 1)]);
    }

    #[test]
    fn a_module_is_a_whole_number_of_device_pixels_at_every_scale() {
        let row = "1".repeat(57);
        let scan = Scan::of(&offered(&vec![row.as_str(); 57])).unwrap();
        for scale in [1.0_f32, 1.25, 1.5, 2.0, 3.0] {
            let device = f32::from(scan.module(scale)) * scale;
            assert!((device - device.round()).abs() < 1e-3, "{scale}: {device}");
            assert!(f32::from(scan.side(scale)) <= TARGET_SIDE, "{scale}");
            assert_eq!(scan.margin(scale), scan.module(scale) * 4.0);
        }
    }
}
