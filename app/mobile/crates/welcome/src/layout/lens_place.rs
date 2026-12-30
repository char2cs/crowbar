use sheet::Frame;

const MARKS: f32 = 236.0;
const MARKS_CLOSER: f32 = 34.0;
const BESIDE_MARKS: f32 = 32.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct LensPlace {
    pub(crate) frame: Frame,
    pub(crate) corner: f32,
}

impl LensPlace {
    pub(crate) fn round(frame: Frame) -> Self {
        Self {
            frame,
            corner: frame.height / 2.0,
        }
    }

    pub(crate) fn toward(
        self,
        other: Self,
        share: f32,
    ) -> Self {
        let mix = |from: f32, to: f32| (to - from).mul_add(share, from);
        let (from, to) = (self.frame, other.frame);
        let frame = Frame {
            x: mix(from.x, to.x),
            y: mix(from.y, to.y),
            width: mix(from.width, to.width),
            height: mix(from.height, to.height),
        };
        let corner = mix(self.corner, other.corner);
        Self { frame, corner }
    }

    pub(crate) fn rounded(&self) -> f32 {
        self.corner.min(self.frame.height / 2.0)
    }

    pub(crate) fn marks(
        &self,
        lock: f32,
    ) -> Frame {
        let room = self.frame.height - BESIDE_MARKS;
        square_within(self.frame, lock.mul_add(-MARKS_CLOSER, MARKS.min(room)))
    }
}

pub(crate) fn square_within(
    frame: Frame,
    side: f32,
) -> Frame {
    Frame {
        x: frame.x + (frame.width - side) / 2.0,
        y: frame.y + (frame.height - side) / 2.0,
        width: side,
        height: side,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const fn place(
        sides: [f32; 4],
        corner: f32,
    ) -> LensPlace {
        let [x, y, width, height] = sides;
        let frame = Frame {
            x,
            y,
            width,
            height,
        };
        LensPlace { frame, corner }
    }

    const BUTTON: LensPlace = place([28.0, 770.0, 346.0, 54.0], 27.0);
    const CAMERA: LensPlace = place([16.0, 116.0, 370.0, 404.0], 44.0);
    const HALF_WAY: LensPlace = place([22.0, 443.0, 358.0, 229.0], 35.5);

    #[test]
    fn it_grows_from_one_place_to_the_other() {
        for (share, wanted) in [(0.0, BUTTON), (0.5, HALF_WAY), (1.0, CAMERA)] {
            assert_eq!(BUTTON.toward(CAMERA, share), wanted, "{share}");
        }
    }

    #[test]
    fn it_is_never_rounder_than_a_pill() {
        let flat = place([0.0, 0.0, 100.0, 40.0], 44.0);
        assert!((flat.rounded() - 20.0).abs() < f32::EPSILON);
    }

    #[test]
    fn the_marks_close_in_on_a_code_and_stay_in_a_low_camera() {
        const CASES: [(f32, f32, f32); 3] = [
            (404.0, 0.0, 236.0),
            (404.0, 1.0, 202.0),
            (197.0, 0.0, 165.0),
        ];
        for (height, lock, wanted) in CASES {
            let marks = place([16.0, 116.0, 370.0, height], 44.0).marks(lock);
            assert_eq!((marks.width, marks.height), (wanted, wanted), "{height}");
        }
    }
}
