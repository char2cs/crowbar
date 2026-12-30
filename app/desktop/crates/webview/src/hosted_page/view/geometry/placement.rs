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

    #[must_use]
    pub fn page_in_clip(self) -> Bounds {
        let Self { page, clip, .. } = self;
        Bounds {
            x: page.x - clip.x,
            y: page.y - clip.y,
            ..page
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

    #[test]
    fn a_placed_page_sits_where_it_is_from_its_clip_s_corner() {
        let page = Bounds {
            x: 10.0,
            y: 20.0,
            width: 300.0,
            height: 200.0,
        };
        let clip = Bounds {
            x: 40.0,
            y: 25.0,
            width: 270.0,
            height: 195.0,
        };
        let placement = Placement {
            page,
            clip,
            opacity: 1.0,
        };
        assert_eq!(
            placement.page_in_clip().sides(),
            [-30.0, -5.0, 300.0, 200.0]
        );
    }
}
