use std::collections::BTreeMap;

use sheet::{Face, Frame, GlassButton, Mark};

const HALF: f32 = 0.5;

pub(crate) fn merged(placed: Vec<GlassButton>) -> Vec<GlassButton> {
    let nobody = BTreeMap::<String, Vec<GlassButton>>::new();
    let spots = placed.into_iter().fold(nobody, |mut spots, button| {
        spots.entry(button.spot.clone()).or_default().push(button);
        spots
    });
    let spots = spots.into_values();
    spots.filter_map(|spot| one_of(&spot)).collect()
}

fn one_of(spot: &[GlassButton]) -> Option<GlassButton> {
    let whole: f32 = spot.iter().map(|button| button.face.share()).sum();
    if whole < HALF {
        return None;
    }
    let share = |button: &GlassButton| button.face.share() / whole;
    let by_share = |one: &&GlassButton, other: &&GlassButton| share(one).total_cmp(&share(other));
    let most = spot.iter().max_by(by_share)?.clone();
    let seen = ((whole - HALF) / (1.0 - HALF)).min(1.0);
    let middle = |side: fn(&Frame) -> f32| {
        let sides = spot
            .iter()
            .map(|button| side(&button.frame) * share(button));
        sides.sum()
    };
    let frame = Frame {
        x: middle(|frame| frame.x),
        y: middle(|frame| frame.y),
        ..most.frame
    };
    let marks = marks_of(spot, seen / whole);
    let face = Face { marks, ..most.face };
    Some(GlassButton {
        frame,
        face,
        ..most
    })
}

fn marks_of(
    spot: &[GlassButton],
    seen: f32,
) -> Vec<Mark> {
    let all = spot.iter().flat_map(|button| button.face.marks.clone());
    let together = all.fold(Vec::new(), with);
    let dimmed = together.into_iter().map(|mark| Mark {
        share: mark.share * seen,
        ..mark
    });
    dimmed.filter(|mark| mark.share > 0.0).collect()
}

fn with(
    mut marks: Vec<Mark>,
    mark: Mark,
) -> Vec<Mark> {
    let same = marks.iter_mut().find(|other| other.symbol == mark.symbol);
    if let Some(same) = same {
        same.share += mark.share;
        return marks;
    }
    marks.push(mark);
    marks
}

#[cfg(test)]
mod tests {
    use ui::IconName;

    use super::*;
    use crate::test_support::named::named;

    type Way = (&'static str, IconName);

    const CODE: Way = ("Code", IconName::Code);
    const X: Way = ("X", IconName::X);

    fn button(
        spot: &str,
        way: Way,
        (x, share): (f32, f32),
    ) -> GlassButton {
        let frame = Frame::square((x, 0.0), 44.0);
        GlassButton {
            spot: spot.to_owned(),
            frame,
            face: Face::new((way.0, way.0), way.1).seen_by(share),
        }
    }

    type Shown<'a> = Option<(&'a str, f32, &'a [(IconName, f32)])>;

    #[test]
    fn two_that_share_a_spot_turn_into_one_another_on_the_same_glass() {
        type Case<'a> = (f32, f32, &'a str, [(IconName, f32); 2]);
        const CASES: [Case<'_>; 2] = [
            (
                0.75,
                24.5,
                "Code",
                [(IconName::Code, 0.75), (IconName::X, 0.25)],
            ),
            (
                0.25,
                49.5,
                "X",
                [(IconName::Code, 0.25), (IconName::X, 0.75)],
            ),
        ];
        for (share, x, id, marks) in CASES {
            let found = merged(vec![
                button("one", CODE, (12.0, share)),
                button("one", X, (62.0, 1.0 - share)),
            ]);
            assert_eq!(found.len(), 1);
            assert_eq!((found[0].frame.x, found[0].face.id.as_str()), (x, id));
            let found = found[0].face.marks.iter();
            let found: Vec<_> = found
                .map(|mark| (mark.symbol.clone(), mark.share))
                .collect();
            assert_eq!(found, named(&marks));
        }
    }

    #[test]
    fn one_alone_comes_once_half_of_its_page_is_there() {
        const CASES: [(f32, Shown<'_>); 4] = [
            (0.25, None),
            (0.5, Some(("X", 12.0, &[]))),
            (0.75, Some(("X", 12.0, &[(IconName::X, 0.5)]))),
            (1.0, Some(("X", 12.0, &[(IconName::X, 1.0)]))),
        ];
        for (share, want) in CASES {
            let found = merged(vec![button("one", X, (12.0, share))]);
            let marks: Vec<_> = found
                .iter()
                .flat_map(|button| &button.face.marks)
                .map(|mark| (mark.symbol.clone(), mark.share))
                .collect();
            let shown = found.first();
            let shown = shown.map(|one| (one.face.id.as_str(), one.frame.x));
            assert_eq!(shown, want.map(|(id, x, _)| (id, x)), "{share}");
            let wanted = want.map_or_default(|(_, _, marks)| named(marks));
            assert_eq!(marks, wanted, "{share}");
        }
    }

    #[test]
    fn the_same_symbol_stays_as_it_is_and_other_spots_are_left_alone() {
        let found = merged(vec![
            button("one", X, (12.0, 0.5)),
            button("two", X, (80.0, 1.0)),
            button("one", X, (12.0, 0.5)),
        ]);
        let shares = found.iter().map(|button| button.face.marks.len());
        assert_eq!(shares.collect::<Vec<_>>(), [1, 1]);
        assert!(found.iter().all(|button| button.face.share() >= 1.0));
    }
}
