use gpui::{Bounds, Pixels};
use serde::Serialize;

const LOGICAL: f32 = 1.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub(crate) struct WindowEntry {
    x: i32,
    y: i32,
    width: i32,
    height: i32,
}

impl WindowEntry {
    pub(crate) fn of(bounds: Bounds<Pixels>) -> Self {
        let whole = bounds.to_device_pixels(LOGICAL);
        Self {
            x: i32::from(whole.origin.x),
            y: i32::from(whole.origin.y),
            width: i32::from(whole.size.width),
            height: i32::from(whole.size.height),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    #[test]
    fn the_window_reports_its_position_and_size_in_whole_pixels() {
        let entry = WindowEntry::of(Bounds::new(
            point(px(10.0), px(-20.0)),
            size(px(1440.4), px(900.0)),
        ));
        assert_eq!(
            serde_json::to_string(&entry).unwrap(),
            r#"{"x":10,"y":-20,"width":1440,"height":900}"#
        );
    }
}
