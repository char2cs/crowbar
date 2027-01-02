use stage::{Page, PagePlace, Scene, Sides};
use webview::CardSide;

const CORNER: f32 = 52.0;
const HAIRLINE: f32 = 1.0;
const QUICKLY: f32 = 8.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Seen {
    pub(crate) page: Page,
    pub(crate) x: f32,
    pub(crate) width: f32,
    pub(crate) sides: Sides,
    pub(crate) shade: f32,
    pub(crate) line: f32,
    pub(crate) from: f32,
    pub(crate) to: f32,
    pub(crate) body: (f32, f32),
    pub(crate) round: (f32, f32),
    pub(crate) under: Option<CardSide>,
}

impl Seen {
    fn of(place: &PagePlace) -> Self {
        Self {
            page: place.page,
            x: place.x,
            width: place.width,
            sides: place.sides,
            shade: place.shade,
            line: 0.0,
            from: place.x,
            to: place.x + place.width,
            body: (place.x, place.x + place.width),
            round: (0.0, 0.0),
            under: None,
        }
    }

    fn rounded(
        mut self,
        (screen, files): (f32, Option<f32>),
    ) -> Self {
        let is_card = self.page != Page::Files && self.width >= screen;
        if !is_card {
            self.line = line_at(self.x);
            self.body.0 = self.x + self.line;
            return self;
        }
        self.round.0 = radius(self.x / screen);
        let files = files.filter(|_| self.page == Page::Code);
        self.round.1 = files.map_or_default(|files| radius(-self.x / files));
        self
    }

    pub(crate) fn reach(&self) -> f32 {
        if self.under == Some(CardSide::Left) {
            return CORNER;
        }
        0.0
    }

    pub(crate) fn is_card(&self) -> bool {
        self.round != (0.0, 0.0)
    }

    fn within(
        self,
        (left, right): (f32, f32),
    ) -> Self {
        Self {
            from: self.from.max(left),
            to: self.to.min(right),
            body: (self.body.0.max(left), self.body.1.min(right)),
            ..self
        }
    }

    fn beneath(
        mut self,
        above: &Self,
    ) -> Self {
        let (from, to) = (above.x, above.x + above.width);
        let is_beside = to <= self.from && above.round.1 <= 0.0;
        if is_beside || from >= self.to {
            return self;
        }
        if from <= self.from {
            self.under = above.is_card().then_some(CardSide::Left);
            self.from = to - above.round.1;
            self.body.0 = to;
            self.line = 0.0;
            return self;
        }
        self.under = above.is_card().then_some(CardSide::Right);
        self.to = from + above.round.0;
        self.body.1 = from;
        self
    }

    pub(crate) fn from_bottom_to_top(
        scene: &Scene,
        width: f32,
    ) -> Vec<Self> {
        let room = (scene.push, width);
        let card = width - (scene.push - scene.shift);
        let files = scene.visible().find(|place| place.page == Page::Files);
        let files = files.map(|files| files.width);
        let places: Vec<_> = scene
            .visible()
            .map(|place| Self::of(place).rounded((card, files)).within(room))
            .collect();
        let cut = |(nth, place): (usize, &Self)| {
            let above = places.iter().skip(nth + 1);
            above.fold(*place, Self::beneath)
        };
        places
            .iter()
            .enumerate()
            .map(cut)
            .filter(|seen| seen.from < seen.to)
            .collect()
    }
}

fn line_at(left: f32) -> f32 {
    if left > 0.0 {
        return HAIRLINE;
    }
    0.0
}

fn radius(moved: f32) -> f32 {
    (moved * QUICKLY).clamp(0.0, 1.0) * CORNER
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use stage::{Gesture, Layer, Moment, Motion, Stage};

    use super::*;

    const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);

    type Row = (Page, f32, f32);
    type Case<'a> = ((Page, u16, f32), Option<(Gesture, f32)>, &'a [Row]);

    fn seen(
        (page, level, width): (Page, u16, f32),
        slide: Option<(Gesture, f32)>,
    ) -> Vec<Row> {
        let moment = Moment {
            now: Instant::now(),
            room: width.into(),
            motion: Motion::Full,
        };
        let mut stage = Stage::resting(page, level, width);
        if let Some((gesture, travelled)) = slide {
            stage.begin(gesture, moment);
            stage.follow(travelled, moment);
        }
        let seen = Seen::from_bottom_to_top(&stage.scene(moment), width);
        let mut rows: Vec<Row> = seen
            .into_iter()
            .map(|seen| (seen.page, seen.body.0.round(), seen.body.1.round()))
            .collect();
        rows.sort_by(|one, other| one.1.total_cmp(&other.1));
        rows
    }

    #[test]
    fn each_page_is_seen_from_where_it_begins_to_where_another_lies_on_it() {
        use Page::{Code, Files, Thread, Threads};
        let cases: [Case<'_>; 8] = [
            ((Threads, 0, 402.0), None, &[(Threads, 0.0, 402.0)]),
            ((Thread, 1, 402.0), None, &[(Thread, 0.0, 402.0)]),
            (
                (Threads, 0, 402.0),
                Some((DEEPER, -100.0)),
                &[(Threads, 0.0, 302.0), (Thread, 302.0, 402.0)],
            ),
            (
                (Threads, 1, 402.0),
                Some((Gesture::Back(Layer::Path), 100.0)),
                &[(Threads, 0.0, 402.0)],
            ),
            (
                (Files, 0, 402.0),
                None,
                &[(Code, 0.0, 50.0), (Files, 50.0, 402.0)],
            ),
            (
                (Code, 0, 402.0),
                Some((DEEPER, -201.0)),
                &[(Code, 0.0, 201.0), (Files, 201.0, 402.0)],
            ),
            (
                (Threads, 0, 402.0),
                Some((Gesture::Strip, 88.0)),
                &[(Threads, 88.0, 402.0)],
            ),
            (
                (Thread, 0, 834.0),
                None,
                &[(Threads, 0.0, 360.0), (Thread, 361.0, 834.0)],
            ),
        ];
        for (start, slide, want) in cases {
            assert_eq!(seen(start, slide), want, "{start:?} {slide:?}");
        }
    }

    #[test]
    fn what_lies_beneath_reaches_into_the_round_corners() {
        let place = |page, x: f32, width: f32| PagePlace {
            page,
            x,
            width,
            visible: true,
            sides: Sides::default(),
            shade: 0.0,
        };
        let cases = [
            (
                place(Page::Threads, -30.0, 402.0),
                place(Page::Thread, 302.0, 402.0),
                (-30.0, 354.0),
            ),
            (
                place(Page::Threads, 0.0, 402.0),
                place(Page::Thread, 0.0, 402.0),
                (402.0, 402.0),
            ),
        ];
        for (below, above, want) in cases {
            let above = Seen::of(&above).rounded((402.0, None));
            let seen = Seen::of(&below).beneath(&above);
            assert_eq!((seen.from, seen.to), want, "{below:?}");
        }
        let code = Seen::of(&place(Page::Code, -352.0, 402.0)).rounded((402.0, Some(352.0)));
        assert_eq!(code.round, (0.0, CORNER));
    }

    type Look = (Page, (f32, f32), Option<CardSide>);
    type Pushed<'a> = ((Page, f32), (Gesture, f32), &'a [Look]);

    fn looks(
        stage: &mut Stage,
        slide: (Gesture, f32),
        width: f32,
    ) -> Vec<Look> {
        let moment = Moment {
            now: Instant::now(),
            room: width.into(),
            motion: Motion::Full,
        };
        stage.begin(slide.0, moment);
        stage.follow(slide.1, moment);
        let seen = Seen::from_bottom_to_top(&stage.scene(moment), width);
        let looks = seen.iter().map(|seen| (seen.page, seen.round, seen.under));
        looks.collect()
    }

    #[test]
    fn a_page_that_is_pushed_or_lies_over_another_is_a_card() {
        use Page::{Code, Files, Thread, Threads};
        const LEFT: (f32, f32) = (CORNER, 0.0);
        const FLAT: (f32, f32) = (0.0, 0.0);
        let under = Some(CardSide::Right);
        let cases: [Pushed<'_>; 4] = [
            (
                (Threads, 402.0),
                (Gesture::Strip, 88.0),
                &[(Threads, LEFT, None)],
            ),
            ((Threads, 834.0), (Gesture::Strip, 88.0), &[]),
            (
                (Threads, 402.0),
                (DEEPER, -200.0),
                &[(Threads, FLAT, under), (Thread, LEFT, None)],
            ),
            (
                (Code, 402.0),
                (DEEPER, -201.0),
                &[
                    (Files, FLAT, Some(CardSide::Left)),
                    (Code, (0.0, CORNER), None),
                ],
            ),
        ];
        for ((page, width), slide, want) in cases {
            let mut stage = Stage::resting(page, 0, width);
            let mut found = looks(&mut stage, slide, width);
            found.retain(|(_, round, under)| width < 800.0 || *round != FLAT || under.is_some());
            assert_eq!(found, want, "{page:?} {slide:?}");
        }
    }
}
