use gpui::{Pixels, px};
use store::Offer;

const MARGIN_MODULES: usize = 4;
const TARGET_SIDE: f32 = 232.0;
const DARK: u8 = b'1';
const LIGHT: u8 = b'0';

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Scan {
    modules: Vec<Vec<bool>>,
}

impl Scan {
    pub(crate) fn of(offer: &Offer) -> Option<Self> {
        let side = offer.picture.len();
        let square = |row: &String| {
            row.len() == side && row.bytes().all(|module| module == DARK || module == LIGHT)
        };
        let drawable = side > 0 && offer.picture.iter().all(square);
        let modules = offer
            .picture
            .iter()
            .map(|row| row.bytes().map(|module| module == DARK).collect())
            .collect();
        drawable.then_some(Self { modules })
    }

    pub(crate) fn module(
        &self,
        scale: f32,
    ) -> Pixels {
        let device = (TARGET_SIDE * scale / count(self.modules.len() + 2 * MARGIN_MODULES)).floor();
        px(device.max(1.0) / scale)
    }

    pub(crate) fn side(
        &self,
        scale: f32,
    ) -> Pixels {
        self.module(scale) * count(self.modules.len() + 2 * MARGIN_MODULES)
    }

    pub(crate) fn margin(
        &self,
        scale: f32,
    ) -> Pixels {
        self.module(scale) * count(MARGIN_MODULES)
    }

    pub(crate) fn dark_runs(&self) -> Vec<(usize, usize, usize)> {
        let mut runs = Vec::new();
        for (row, modules) in self.modules.iter().enumerate() {
            let mut column = 0;
            for run in modules.chunk_by(|left, right| left == right) {
                runs.extend(
                    run.first()
                        .filter(|dark| **dark)
                        .map(|_| (column, row, run.len())),
                );
                column += run.len();
            }
        }
        runs
    }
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
    use std::collections::HashMap;

    use url::Url;

    use super::*;

    const LINK: &str = "crowbar://pair?a=studio-mac.local:3737&a=100.64.0.7:3737&c=482913\
                        &f=7c1e94ab00112233445566778899aabbccddeeff00112233445566778899aabb\
                        &n=Studio%20Mac";

    fn offered(picture: &[&str]) -> Offer {
        Offer {
            code: "482 913".to_owned(),
            until: "1:15 AM".to_owned(),
            addresses: Vec::new(),
            fingerprint: "SHA256:7c1e".to_owned(),
            link: LINK.to_owned(),
            picture: picture.iter().map(|row| (*row).to_owned()).collect(),
        }
    }

    #[test]
    fn the_daemon_s_link_reads_back_with_every_part() {
        let link = Url::parse(&offered(&["1"]).link).unwrap();
        assert_eq!((link.scheme(), link.host_str()), ("crowbar", Some("pair")));
        let mut parts: HashMap<String, Vec<String>> = HashMap::new();
        for (key, value) in link.query_pairs() {
            parts
                .entry(key.into_owned())
                .or_default()
                .push(value.into_owned());
        }
        assert_eq!(parts["a"], ["studio-mac.local:3737", "100.64.0.7:3737"]);
        assert_eq!(parts["c"], ["482913"]);
        assert_eq!(parts["f"][0].len(), 64);
        assert_eq!(parts["n"], ["Studio Mac"]);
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
