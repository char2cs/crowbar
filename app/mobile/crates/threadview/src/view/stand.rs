use sheet::{Frame, Insets};
use stage::LevelPlace;

const HALF: f32 = 0.5;
const NO_INSETS: Insets = Insets {
    top: 0.0,
    left: 0.0,
    bottom: 0.0,
    right: 0.0,
};

const LEADING: Frame = Frame {
    x: 12.0,
    y: 6.0,
    width: 44.0,
    height: 44.0,
};

#[derive(Debug, Clone, PartialEq)]
pub struct Stand {
    pub level: u16,
    pub levels: Vec<LevelPlace>,
    pub x: f32,
    pub read: f32,
    pub insets: Insets,
    pub leading: Frame,
    pub words: f32,
}

impl Default for Stand {
    fn default() -> Self {
        Self {
            level: 0,
            levels: Vec::new(),
            x: 0.0,
            read: 1.0,
            insets: NO_INSETS,
            leading: LEADING,
            words: 1.0,
        }
    }
}

impl Stand {
    pub(crate) fn uncovered(
        &self,
        at: usize,
    ) -> f32 {
        let Some(place) = self.levels.get(at) else {
            return 0.0;
        };
        let above = self.levels.get(at + 1);
        above.map_or(place.width, |above| (above.x - place.x).min(place.width))
    }

    pub(crate) fn depth(&self) -> f32 {
        let is_first = |place: &&LevelPlace| place.level == 1;
        let Some(first) = self.levels.iter().find(is_first) else {
            return f32::from(self.level.min(1));
        };
        (1.0 - (first.x - self.x) / first.width).clamp(0.0, 1.0)
    }

    pub(crate) fn titled(&self) -> (u16, f32) {
        let Some(below) = self.levels.len().checked_sub(2) else {
            return (self.level, 1.0);
        };
        let share = self.share_above(below);
        let above = below + usize::from(share >= HALF);
        let level = self.levels.get(above).map_or(self.level, |one| one.level);
        (level, (share - HALF).abs() / HALF)
    }

    pub(crate) fn share_above(
        &self,
        at: usize,
    ) -> f32 {
        let above = self.levels.get(at + 1);
        above.map_or(0.0, |above| {
            (1.0 - (above.x - self.x) / above.width).clamp(0.0, 1.0)
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn level(
        level: u16,
        x: f32,
    ) -> LevelPlace {
        LevelPlace {
            level,
            x,
            width: 400.0,
            shade: 0.0,
        }
    }

    #[test]
    fn a_page_shows_only_what_the_one_above_leaves_free() {
        let stand = Stand {
            level: 1,
            levels: vec![level(0, 80.0), level(1, 300.0)],
            x: 100.0,
            ..Stand::default()
        };
        assert!((stand.uncovered(0) - 220.0).abs() < f32::EPSILON);
        assert!((stand.uncovered(1) - 400.0).abs() < f32::EPSILON);
        assert!((stand.depth() - 0.5).abs() < f32::EPSILON);
        assert!((stand.share_above(0) - 0.5).abs() < f32::EPSILON);
    }

    #[test]
    fn the_title_changes_at_half_of_the_way() {
        let rests = Stand {
            level: 2,
            ..Stand::default()
        };
        assert_eq!(rests.titled(), (2, 1.0));
        for (left, want) in [
            (400.0, (1, 1.0)),
            (300.0, (1, 0.5)),
            (200.0, (2, 0.0)),
            (100.0, (2, 0.5)),
            (0.0, (2, 1.0)),
        ] {
            let mut stand = rests.clone();
            stand.levels = vec![level(1, 0.0), level(2, left)];
            assert_eq!(stand.titled(), want, "{left}");
        }
    }

    #[test]
    fn a_page_that_rests_says_how_deep_it_is() {
        let cases = [
            (0, vec![], 0.0),
            (0, vec![level(0, 0.0)], 0.0),
            (2, vec![level(2, 0.0)], 1.0),
        ];
        for (at, levels, wanted) in cases {
            let mut stand = Stand::default();
            (stand.level, stand.levels) = (at, levels);
            assert!((stand.depth() - wanted).abs() < f32::EPSILON, "{stand:?}");
        }
    }
}
