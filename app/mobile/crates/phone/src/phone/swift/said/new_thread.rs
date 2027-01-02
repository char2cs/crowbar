use sheet::{Frame, Request};
use stage::{Page, PagePlace, Scene};

pub(crate) const TITLE: &str = "New thread";
pub(crate) const WORDS: f32 = 15.0;
const SIDE: f32 = 50.0;
const EDGES: f32 = 52.0;
const PLUS: f32 = 16.0;
const GAP: f32 = 8.0;
const LARGEST_WORDS: f32 = 1.8;
const FROM_THE_RIGHT: f32 = 24.0;
const ABOVE_THE_EDGE: f32 = 10.0;
const LEAST_BELOW: f32 = 26.0;

#[must_use]
pub(crate) fn new_thread(
    scene: &Scene,
    (height, safe_below): (f32, f32),
    width: f32,
) -> Request {
    let list = scene.visible().find(|place| place.page == Page::Threads);
    let Some(list) = list else {
        return Request::HideNewThread;
    };
    let frame = Frame {
        x: list.x + list.width - list.sides.right - FROM_THE_RIGHT - width,
        y: height - (safe_below + ABOVE_THE_EDGE).max(LEAST_BELOW) - SIDE,
        width,
        height: SIDE,
    };
    let is_covered = scene.visible().any(|place| lies_on(place, frame));
    if is_covered {
        return Request::HideNewThread;
    }
    let title = TITLE.to_owned();
    Request::NewThread { title, frame }
}

pub(crate) fn button_width(
    words: f32,
    scale: f32,
) -> f32 {
    if scale > LARGEST_WORDS {
        return SIDE;
    }
    (EDGES + PLUS + GAP + words).ceil()
}

fn lies_on(
    place: &PagePlace,
    frame: Frame,
) -> bool {
    let is_another = place.page != Page::Threads;
    is_another && place.x < frame.x + frame.width && place.x + place.width > frame.x
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use stage::{Gesture, Layer, Moment, Motion, Stage};

    use super::*;

    const HEIGHT: f32 = 874.0;
    const WIDE: f32 = 74.0;
    const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);

    fn left_of_button(
        (page, width): (Page, f32),
        slide: Option<(Gesture, f32)>,
    ) -> Option<f32> {
        let moment = Moment {
            now: Instant::now(),
            room: width.into(),
            motion: Motion::Full,
        };
        let mut stage = Stage::resting(page, 0, width);
        if let Some((gesture, travelled)) = slide {
            stage.begin(gesture, moment);
            stage.follow(travelled, moment);
        }
        match new_thread(
            &stage.scene(moment),
            (HEIGHT, 34.0),
            button_width(WIDE, 1.0),
        ) {
            Request::NewThread { frame, .. } => Some(frame.x),
            _ => None,
        }
    }

    #[test]
    fn the_button_moves_with_the_list_and_never_stands_over_a_thread() {
        type Case = ((Page, f32), Option<(Gesture, f32)>, Option<f32>);
        const CASES: [Case; 7] = [
            ((Page::Threads, 402.0), None, Some(228.0)),
            (
                (Page::Threads, 402.0),
                Some((Gesture::Strip, 40.0)),
                Some(268.0),
            ),
            ((Page::Threads, 402.0), Some((DEEPER, -20.0)), Some(222.0)),
            ((Page::Threads, 402.0), Some((DEEPER, -120.0)), None),
            ((Page::Thread, 402.0), None, None),
            ((Page::Thread, 834.0), None, Some(186.0)),
            ((Page::Code, 834.0), None, None),
        ];
        for (start, slide, want) in CASES {
            let found = left_of_button(start, slide).map(f32::round);
            assert_eq!(found, want, "{start:?} {slide:?}");
        }
    }

    #[test]
    fn the_button_has_its_words_as_long_as_they_fit() {
        let cases = [(1.0, 150.0), (1.8, 150.0), (1.9, SIDE), (3.0, SIDE)];
        for (scale, want) in cases {
            assert!(
                (button_width(WIDE, scale) - want).abs() < f32::EPSILON,
                "{scale}"
            );
        }
    }

    #[test]
    fn the_button_stands_above_the_edge_of_the_glass() {
        let moment = Moment {
            now: Instant::now(),
            room: 402.0.into(),
            motion: Motion::Full,
        };
        let scene = Stage::resting(Page::Threads, 0, 402.0).scene(moment);
        for (safe_below, want) in [(34.0, 780.0), (0.0, 798.0), (20.0, 794.0)] {
            let said = new_thread(&scene, (HEIGHT, safe_below), SIDE);
            let top = said.to_json().unwrap();
            assert!(top.contains(&format!(r#""y":{want:?},"#)), "{top}");
        }
    }
}
