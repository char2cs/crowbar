use gpui::{Bounds, Pixels, px, size};

const SAME: Pixels = px(0.01);

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct WebPlace {
    pub page: Bounds<Pixels>,
    pub seen: Bounds<Pixels>,
    pub covered: Pixels,
}

impl WebPlace {
    pub(crate) fn risen(
        self,
        covered: Pixels,
    ) -> Self {
        let by = covered - self.covered;
        Self {
            page: shortened(self.page, by),
            seen: shortened(self.seen, by),
            covered,
        }
    }

    pub(crate) fn is_like(
        self,
        other: Self,
    ) -> bool {
        let mut both = self.edges().zip(other.edges());
        both.all(|(one, other)| (one - other).abs() < SAME)
    }

    fn edges(self) -> impl Iterator<Item = Pixels> {
        let edges = |bounds: Bounds<Pixels>| {
            let (origin, size) = (bounds.origin, bounds.size);
            [origin.x, origin.y, size.width, size.height]
        };
        let edges = edges(self.page).into_iter().chain(edges(self.seen));
        edges.chain([self.covered])
    }
}

fn shortened(
    bounds: Bounds<Pixels>,
    by: Pixels,
) -> Bounds<Pixels> {
    let height = (bounds.size.height - by).max(Pixels::ZERO);
    Bounds::new(bounds.origin, size(bounds.size.width, height))
}

#[cfg(test)]
mod tests {
    use gpui::point;

    use super::*;

    #[test]
    fn a_place_that_rises_is_as_much_shorter_as_the_keyboard_covers() {
        const CASES: [(f32, f32, bool); 3] = [
            (34.0, 400.0, true),
            (300.0, 134.0, false),
            (900.0, 0.0, false),
        ];
        let whole = Bounds::new(point(px(0.0), px(50.0)), size(px(300.0), px(400.0)));
        let place = WebPlace {
            page: whole,
            seen: whole,
            covered: px(34.0),
        };
        for (covered, height, is_like) in CASES {
            let risen = place.risen(px(covered));
            assert_eq!(risen.page.size.height, px(height), "{covered}");
            assert_eq!(risen.seen.origin, whole.origin, "{covered}");
            assert_eq!(risen.is_like(place), is_like, "{covered}");
        }
    }
}
