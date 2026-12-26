use crate::hosted_page::view::Bounds;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Placement {
    pub page: Bounds,
    pub clip: Bounds,
    pub opacity: f32,
}

impl Placement {
    #[must_use]
    pub fn whole(bounds: Bounds) -> Self {
        Self {
            page: bounds,
            clip: bounds,
            opacity: 1.0,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_whole_page_fills_its_clip_and_shows_fully() {
        let bounds = Bounds {
            x: 1.0,
            y: 2.0,
            width: 3.0,
            height: 4.0,
        };
        let placement = Placement::whole(bounds);
        assert_eq!((placement.page, placement.clip), (bounds, bounds));
        assert!((placement.opacity - 1.0).abs() < f32::EPSILON, "opaque");
    }
}
