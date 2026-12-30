use objc2_core_foundation::{CGPoint, CGRect, CGSize};

const SIDES: usize = 4;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct PagePlace {
    pub seen: [f64; SIDES],
    pub page: [f64; SIDES],
}

impl PagePlace {
    pub(super) fn seen(self) -> CGRect {
        rect(self.seen)
    }

    pub(super) fn page(self) -> CGRect {
        rect(self.page)
    }
}

fn rect([x, y, width, height]: [f64; SIDES]) -> CGRect {
    CGRect::new(
        CGPoint::new(x, y),
        CGSize::new(width.max(0.0), height.max(0.0)),
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_that_is_covered_whole_has_no_width_left_and_none_below_zero() {
        let place = PagePlace {
            seen: [10.0, 20.0, -5.0, 40.0],
            page: [-30.0, 0.0, 390.0, 40.0],
        };
        assert_eq!(place.seen().size, CGSize::new(0.0, 40.0));
        assert_eq!(place.page().origin, CGPoint::new(-30.0, 0.0));
    }
}
