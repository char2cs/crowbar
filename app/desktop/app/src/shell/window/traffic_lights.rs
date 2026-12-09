use gpui::{App, Pixels, Point, Window, point, px};

const TRAFFIC_LIGHT_X: f32 = 12.0;
pub(crate) const CHROME_ROW_HEIGHT: f32 = 44.0;
// PLATFORM: macos draws its standard window buttons fourteen points tall.
const TRAFFIC_LIGHT_HEIGHT: f32 = 14.0;

pub(crate) fn position() -> Point<Pixels> {
    point(px(TRAFFIC_LIGHT_X), px(top(CHROME_ROW_HEIGHT)))
}

pub(crate) fn centred_in(row_height: f32) -> Point<Pixels> {
    point(px(0.0), px(top(row_height) - top(CHROME_ROW_HEIGHT)))
}

pub(crate) fn follow(
    window: &mut Window,
    cx: &mut App,
    shift: Point<Pixels>,
) {
    let lights = window.use_keyed_state("traffic-lights", cx, |_, _| TrafficLights::default());
    lights.update(cx, |lights, _| lights.moved(shift, |at| place(window, at)));
}

#[derive(Default)]
struct TrafficLights {
    shift: Point<Pixels>,
}

impl TrafficLights {
    fn moved(
        &mut self,
        shift: Point<Pixels>,
        place: impl FnOnce(Point<Pixels>),
    ) {
        if shift == self.shift {
            return;
        }
        self.shift = shift;
        place(position() + shift);
    }
}

#[cfg(target_os = "macos")]
fn place(
    window: &Window,
    at: Point<Pixels>,
) {
    window.set_traffic_light_position(at);
}

#[cfg(not(target_os = "macos"))]
fn place(
    _: &Window,
    _: Point<Pixels>,
) {
}

// PLATFORM: macos window buttons get their top edge at this offset under GPUI.
fn top(row_height: f32) -> f32 {
    (row_height - TRAFFIC_LIGHT_HEIGHT) / 2.0
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_traffic_lights_are_centred_in_the_chrome_row() {
        let cases = [(CHROME_ROW_HEIGHT, 15.0), (TRAFFIC_LIGHT_HEIGHT, 0.0)];
        for (row, expected) in cases {
            assert_eq!(top(row), expected, "row {row}");
            assert_eq!(
                top(row) + TRAFFIC_LIGHT_HEIGHT / 2.0,
                row / 2.0,
                "centred in {row}"
            );
        }
    }

    #[test]
    fn the_window_is_told_only_when_the_header_moves() {
        let mut lights = TrafficLights::default();
        let mut placed = Vec::new();
        for shift in [0.0, 0.0, 5.0, 5.0, 0.0] {
            let shift = point(px(shift), px(shift));
            lights.moved(shift, |at| placed.push(at));
        }
        let moved = position() + point(px(5.0), px(5.0));
        assert_eq!(placed, [moved, position()]);
    }

    #[test]
    fn a_shorter_row_lifts_the_buttons_so_they_stay_centred_in_it() {
        let cases = [(CHROME_ROW_HEIGHT, 0.0), (42.0, -1.0), (48.0, 2.0)];
        for (row, lifted) in cases {
            let at = position() + centred_in(row);
            assert_eq!(at, point(px(TRAFFIC_LIGHT_X), px(top(row))), "row {row}");
            assert_eq!(centred_in(row).y, px(lifted), "row {row}");
        }
    }

    #[test]
    fn the_buttons_keep_the_tauri_left_inset() {
        assert_eq!(position(), point(px(TRAFFIC_LIGHT_X), px(15.0)));
    }
}
