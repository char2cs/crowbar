use crate::span::Span;

pub(crate) const ROW_HEIGHT: f32 = 44.0;
pub(crate) const SLOT_MIN: f32 = 112.0;
pub(crate) const SLOT_MAX: f32 = 240.0;
pub(crate) const BODY_INSET: f32 = 3.0;
pub(crate) const BODY_TOP: f32 = 8.0;
pub(crate) const BODY_HEIGHT: f32 = 30.0;
pub(crate) const JOINED_DEPTH: f32 = ROW_HEIGHT - BODY_TOP;

// PLATFORM: macOS draws its traffic lights over the top-left of the strip.
#[cfg(target_os = "macos")]
pub(crate) const LIGHTS_PADDING: f32 = 88.0;
#[cfg(not(target_os = "macos"))]
pub(crate) const LIGHTS_PADDING: f32 = 28.0;
#[cfg(target_os = "macos")]
pub(crate) const LIGHTS_CLIP: f32 = LIGHTS_PADDING - FLARE_BLEED;
#[cfg(not(target_os = "macos"))]
pub(crate) const LIGHTS_CLIP: f32 = 0.0;
pub(crate) const END_PADDING: f32 = 8.0;
pub(crate) const SIDEBAR_END_PADDING: f32 = 20.0;
pub(crate) const TOGGLE_SIZE: f32 = 28.0;
pub(crate) const LEAD_TOGGLE_GAP: f32 = 14.0;
pub(crate) const TRAIL_TOGGLE_GAP: f32 = 6.0;
pub(crate) const FLARE_BLEED: f32 = 12.0;
pub(crate) const TABS_TAIL: f32 = 6.0;
pub(crate) const EDGE_BAND: f32 = 36.0;
pub(crate) const EDGE_SPEED: f32 = 14.0;
pub(crate) const DETACH_DISTANCE: f32 = 15.0;

pub(crate) fn body_width(slot: f32) -> f32 {
    slot - 2.0 * BODY_INSET
}

pub(crate) fn slot_width(
    count: usize,
    available: f32,
) -> f32 {
    if count == 0 {
        return SLOT_MAX;
    }
    (available / as_float(count)).clamp(SLOT_MIN, SLOT_MAX)
}

pub(crate) fn slots(
    count: usize,
    available: f32,
) -> Vec<Span> {
    let width = slot_width(count, available);
    (0..count)
        .map(|index| Span {
            x: as_float(index) * width,
            width,
        })
        .collect()
}

pub(crate) fn as_float(count: usize) -> f32 {
    f32::from(u16::try_from(count).unwrap_or(u16::MAX))
}

pub(crate) fn edge_scroll_step(
    x: f32,
    strip: Span,
) -> f32 {
    let from_left = x - strip.x;
    let from_right = strip.end() - x;
    if from_left < EDGE_BAND {
        return -ramp(from_left);
    }
    if from_right < EDGE_BAND {
        return ramp(from_right);
    }
    0.0
}

fn ramp(distance: f32) -> f32 {
    let t = (1.0 - distance / EDGE_BAND).clamp(0.0, 1.0);
    (t * EDGE_SPEED).round().max(1.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    const WIDTH_CASES: &[(usize, f32, f32)] = &[
        (1, 900.0, 240.0),
        (3, 900.0, 240.0),
        (4, 900.0, 225.0),
        (8, 900.0, 112.5),
        (20, 900.0, 112.0),
        (0, 900.0, 240.0),
    ];

    #[test]
    fn slots_are_240_wide_and_shrink_to_112() {
        for (count, available, expected) in WIDTH_CASES {
            assert_eq!(
                slot_width(*count, *available),
                *expected,
                "{count} tabs in {available}"
            );
        }
    }

    #[test]
    fn a_tab_body_sits_3px_inside_its_slot() {
        assert_eq!(body_width(SLOT_MAX), 234.0);
    }

    #[test]
    fn slots_are_laid_end_to_end_from_zero() {
        let laid = slots(3, 900.0);
        let starts: Vec<f32> = laid.iter().map(|span| span.x).collect();
        assert_eq!(starts, vec![0.0, 240.0, 480.0], "starts");
    }

    #[test]
    fn the_strip_scrolls_faster_the_closer_the_pointer_is_to_an_end() {
        let strip = Span {
            x: 0.0,
            width: 600.0,
        };
        assert_eq!(edge_scroll_step(300.0, strip), 0.0, "middle");
        assert_eq!(edge_scroll_step(0.0, strip), -14.0, "left edge");
        assert_eq!(edge_scroll_step(600.0, strip), 14.0, "right edge");
        assert!(
            edge_scroll_step(30.0, strip).abs() < edge_scroll_step(5.0, strip).abs(),
            "ramps up"
        );
        assert_eq!(
            edge_scroll_step(35.0, strip),
            -1.0,
            "never below one pixel inside the band"
        );
    }
}
