use layout::{Rect, SASH_THICKNESS};

pub(crate) fn beside_edges(
    clip: Rect,
    hole: Rect,
) -> Rect {
    let (end, hole_end) = (clip.x + clip.width, hole.x + hole.width);
    let x = snapped(clip.x - hole.x, (hole.x, clip.x));
    let right = snapped(hole_end - end, (hole_end, end));
    Rect {
        x,
        width: right - x,
        ..clip
    }
}

fn snapped(
    gap: f32,
    (pane_edge, own): (f32, f32),
) -> f32 {
    if (0.0..=SASH_THICKNESS).contains(&gap) {
        return pane_edge;
    }
    own
}

#[cfg(test)]
mod tests {
    use super::*;

    const HOLE: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 400.0,
        height: 300.0,
    };

    #[test]
    fn a_chat_a_sash_off_the_pane_s_edge_keeps_that_edge() {
        let sash = SASH_THICKNESS;
        let cases = [
            (
                (sash, 400.0 - 2.0 * sash),
                (0.0, 400.0),
                "a sash off both edges",
            ),
            ((0.0, 200.0), (0.0, 200.0), "flush left, far from the right"),
            (
                (sash + 1.0, 100.0),
                (sash + 1.0, sash + 101.0),
                "further than a sash",
            ),
        ];
        for ((x, width), (left, right), why) in cases {
            let clip = Rect { x, width, ..HOLE };
            let kept = beside_edges(clip, HOLE);
            assert_eq!((kept.x, kept.x + kept.width), (left, right), "{why}");
        }
    }
}
