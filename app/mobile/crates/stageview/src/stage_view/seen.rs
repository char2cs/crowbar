use stage::{Page, PagePlace, Scene};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Seen {
    pub(crate) page: Page,
    pub(crate) x: f32,
    pub(crate) width: f32,
    pub(crate) shade: f32,
    pub(crate) from: f32,
    pub(crate) to: f32,
}

impl Seen {
    fn of(place: &PagePlace) -> Self {
        Self {
            page: place.page,
            x: place.x,
            width: place.width,
            shade: place.shade,
            from: place.x,
            to: place.x + place.width,
        }
    }

    fn within(
        self,
        (left, right): (f32, f32),
    ) -> Self {
        Self {
            from: self.from.max(left),
            to: self.to.min(right),
            ..self
        }
    }

    fn beneath(
        mut self,
        above: &Self,
    ) -> Self {
        let (from, to) = (above.x, above.x + above.width);
        if to <= self.from || from >= self.to {
            return self;
        }
        if from <= self.from {
            self.from = to;
            return self;
        }
        self.to = from;
        self
    }

    pub(crate) fn from_bottom_to_top(
        scene: &Scene,
        width: f32,
    ) -> Vec<Self> {
        let room = (scene.push, width);
        let places: Vec<_> = scene
            .visible()
            .map(|place| Self::of(place).within(room))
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
            width,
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
            .map(|seen| (seen.page, seen.from.round(), seen.to.round()))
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
                &[(Threads, 0.0, 360.0), (Thread, 360.0, 834.0)],
            ),
        ];
        for (start, slide, want) in cases {
            assert_eq!(seen(start, slide), want, "{start:?} {slide:?}");
        }
    }
}
