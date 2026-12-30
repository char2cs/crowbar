use stage::{Page, Scene};
use webview::{Bounds, Placement};

pub const HEADER: f32 = 116.0;

#[must_use]
pub fn web_page(
    scene: &Scene,
    (width, height): (f32, f32),
) -> Option<Placement> {
    let place = scene.visible().find(|place| place.page == Page::Thread)?;
    let end = place.x + place.width;
    let until = scene
        .visible()
        .skip_while(|above| above.page != Page::Thread)
        .skip(1)
        .map(|above| above.x)
        .fold(end.min(width), f32::min);
    let from = place.x.max(0.0);
    let spanning = |left: f32, right: f32| Bounds {
        x: left.into(),
        y: HEADER.into(),
        width: (right - left).max(0.0).into(),
        height: (height - HEADER).max(0.0).into(),
    };
    Some(Placement {
        page: spanning(place.x, end),
        clip: spanning(from, until),
        opacity: 1.0,
    })
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use stage::{Gesture, Layer, Moment, Motion, Stage};

    use super::*;

    const SIZE: (f32, f32) = (400.0, 800.0);

    fn seen_after(
        page: Page,
        gesture: Gesture,
        travelled: f32,
    ) -> Option<[f64; 4]> {
        let moment = Moment {
            now: Instant::now(),
            width: SIZE.0,
            motion: Motion::Full,
        };
        let mut stage = Stage::resting(page, 0, SIZE.0);
        stage.begin(gesture, moment);
        stage.follow(travelled, moment);
        web_page(&stage.scene(moment), SIZE).map(|placed| {
            [
                placed.page.x,
                placed.clip.x,
                placed.clip.width,
                placed.clip.height,
            ]
        })
    }

    #[test]
    fn a_web_page_is_seen_from_the_window_s_edge_to_the_page_over_it() {
        const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);
        type Case = (Page, f32, Option<[f64; 4]>);
        const CASES: [Case; 4] = [
            (Page::Threads, 0.0, None),
            (Page::Threads, -100.0, Some([300.0, 300.0, 100.0, 684.0])),
            (Page::Thread, 0.0, Some([0.0, 0.0, 400.0, 684.0])),
            (Page::Thread, -100.0, Some([-30.0, 0.0, 300.0, 684.0])),
        ];
        for (page, travelled, want) in CASES {
            let seen = seen_after(page, DEEPER, travelled);
            assert_eq!(
                seen.map(|sides| sides.map(f64::round)),
                want,
                "{page:?} {travelled}"
            );
        }
    }
}
