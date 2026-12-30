use crate::slide::ways::Ways;

const THROW: f32 = 0.18;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Track {
    pub(crate) limits: (f32, f32),
    pub(crate) give: (f32, f32),
    pub(crate) throw: f32,
    pub(crate) ways: Ways,
}

impl Track {
    pub(crate) fn between(
        limits: (f32, f32),
        ways: Ways,
    ) -> Self {
        Self {
            limits,
            give: (0.0, 0.0),
            throw: THROW,
            ways,
        }
    }

    pub(crate) fn drawn(
        &self,
        pulled: f32,
    ) -> f32 {
        let inside = self.inside(pulled);
        (pulled - inside).mul_add(self.give_beside(pulled), inside)
    }

    pub(crate) fn pulled(
        &self,
        drawn: f32,
    ) -> f32 {
        let inside = self.inside(drawn);
        let give = self.give_beside(drawn);
        if give == 0.0 {
            return inside;
        }
        (drawn - inside) / give + inside
    }

    pub(crate) fn landing(
        &self,
        position: f32,
        speed: f32,
    ) -> f32 {
        self.inside(speed.mul_add(self.throw, position).round())
    }

    fn inside(
        &self,
        position: f32,
    ) -> f32 {
        position.clamp(self.limits.0, self.limits.1)
    }

    fn give_beside(
        &self,
        position: f32,
    ) -> f32 {
        if position < self.limits.0 {
            return self.give.0;
        }
        self.give.1
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const WAYS: Ways = Ways::alike(400.0);

    #[test]
    fn beyond_its_limits_a_track_gives_way_a_little_or_not_at_all() {
        let soft = Track {
            give: (0.0, 0.5),
            ..Track::between((0.0, 1.0), WAYS)
        };
        let cases = [
            (Track::between((1.0, 2.0), WAYS), 0.5, 1.0),
            (Track::between((1.0, 2.0), WAYS), 1.5, 1.5),
            (Track::between((1.0, 2.0), WAYS), 2.5, 2.0),
            (soft, 1.5, 1.25),
            (soft, -1.0, 0.0),
        ];
        for (track, pulled, drawn) in cases {
            assert_eq!(track.drawn(pulled), drawn, "{track:?} at {pulled}");
            assert_eq!(track.drawn(track.pulled(drawn)), drawn, "caught at {drawn}");
        }
    }

    #[test]
    fn distance_and_speed_decide_where_it_lands() {
        const CASES: [(f32, f32, f32); 7] = [
            (0.4, 0.0, 0.0),
            (0.6, 0.0, 1.0),
            (0.1, 2.0, 0.0),
            (0.1, 2.5, 1.0),
            (0.9, -2.5, 0.0),
            (0.9, 20.0, 1.0),
            (0.1, -20.0, 0.0),
        ];
        for (position, speed, landing) in CASES {
            let found = Track::between((0.0, 1.0), WAYS).landing(position, speed);
            assert_eq!(found, landing, "{position} at {speed}");
        }
    }
}
