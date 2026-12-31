const SIDES: usize = 4;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Bounds {
    pub x: f64,
    pub y: f64,
    pub width: f64,
    pub height: f64,
}

impl Bounds {
    #[must_use]
    pub fn sides(self) -> [f64; SIDES] {
        [self.x, self.y, self.width, self.height]
    }

    #[must_use]
    pub fn on_whole_points(self) -> Self {
        let (left, top) = (self.x.round(), self.y.round());
        let right = (self.x + self.width).round();
        let bottom = (self.y + self.height).round();
        Self {
            x: left,
            y: top,
            width: right - left,
            height: bottom - top,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_edge_moves_to_its_nearest_whole_point() {
        let cases = [
            ((847.25, 42.0, 441.75, 701.0), (847.0, 42.0, 442.0, 701.0)),
            ((300.0, 10.6, 447.75, 99.8), (300.0, 11.0, 448.0, 99.0)),
            ((12.0, 34.0, 56.0, 78.0), (12.0, 34.0, 56.0, 78.0)),
        ];
        for (given, want) in cases {
            assert_eq!(snapped(given), want, "{given:?}");
        }
    }

    fn snapped((x, y, width, height): (f64, f64, f64, f64)) -> (f64, f64, f64, f64) {
        let bounds = Bounds {
            x,
            y,
            width,
            height,
        }
        .on_whole_points();
        (bounds.x, bounds.y, bounds.width, bounds.height)
    }
}
