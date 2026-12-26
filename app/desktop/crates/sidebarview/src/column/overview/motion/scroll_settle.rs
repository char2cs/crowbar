use gpui::{ScrollHandle, point, px};

#[derive(Debug, Clone)]
pub(in crate::column::overview) struct ScrollSettle {
    handle: ScrollHandle,
    from: f32,
    limit: f32,
    share: f32,
}

impl ScrollSettle {
    pub(in crate::column::overview) fn of(
        handle: ScrollHandle,
        leaving: f32,
        share: f32,
    ) -> Option<Self> {
        let from = -f32::from(handle.offset().y);
        let limit = (f32::from(handle.max_offset().y) - leaving).max(0.0);
        (from > limit && share > 0.0).then_some(Self {
            handle,
            from,
            limit,
            share,
        })
    }

    fn at(
        &self,
        share: f32,
    ) -> f32 {
        let left = (share / self.share).clamp(0.0, 1.0);
        self.limit + (self.from - self.limit) * left
    }

    pub(in crate::column::overview) fn lag(
        &self,
        share: f32,
    ) -> f32 {
        self.from - self.at(share)
    }

    pub(in crate::column::overview) fn apply(
        &self,
        share: f32,
    ) {
        let across = self.handle.offset().x;
        self.handle.set_offset(point(across, px(-self.at(share))));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_scroll_returns_with_the_view() {
        let settle = ScrollSettle {
            handle: ScrollHandle::new(),
            from: 300.0,
            limit: 100.0,
            share: 1.0,
        };
        let cases = [
            (1.2, 300.0),
            (1.0, 300.0),
            (0.5, 200.0),
            (0.0, 100.0),
            (-0.1, 100.0),
        ];
        for (share, offset) in cases {
            settle.apply(share);
            assert_eq!(f32::from(settle.handle.offset().y), -offset, "at {share}");
            assert_eq!(settle.lag(share), 300.0 - offset, "at {share}");
        }
    }

    #[test]
    fn a_tree_that_stays_put_needs_no_settling() {
        assert!(ScrollSettle::of(ScrollHandle::new(), 40.0, 1.0).is_none());
    }
}
