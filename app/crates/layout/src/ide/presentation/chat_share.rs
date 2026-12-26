use crate::ide::presentation::Presentation;
use crate::ide::presentation::view_mode::ViewMode;
use crate::layout::tree::geometry::rect::Rect;
use crate::layout::tree::split::split_node::SASH_THICKNESS;

const CHAT_MIN_BESIDE: f32 = 340.0;
const CHAT_MIN_STACKED: f32 = 160.0;

impl Presentation {
    #[must_use]
    pub fn chat_share_for(
        mode: ViewMode,
        area: Rect,
        wanted: f32,
    ) -> f32 {
        let (total, min) = match mode {
            ViewMode::Stacked => (area.height, CHAT_MIN_STACKED),
            ViewMode::SideBySide | ViewMode::Cover => (area.width, CHAT_MIN_BESIDE),
        };
        let room = (total - SASH_THICKNESS).max(0.0);
        if room < 2.0 * min {
            return 0.5;
        }
        wanted.clamp(min, room - min) / room
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const fn sized((width, height): (f32, f32)) -> Rect {
        Rect {
            x: 0.0,
            y: 0.0,
            width,
            height,
        }
    }

    #[test]
    fn a_dragged_chat_keeps_both_sides_at_develop_s_minimum() {
        let cases = [
            ("beside", ViewMode::SideBySide, (1006.0, 800.0), 600.0, 0.6),
            ("covering", ViewMode::Cover, (1006.0, 800.0), 600.0, 0.6),
            (
                "too narrow",
                ViewMode::SideBySide,
                (1006.0, 800.0),
                100.0,
                0.34,
            ),
            (
                "too wide",
                ViewMode::SideBySide,
                (1006.0, 800.0),
                900.0,
                0.66,
            ),
            ("stacked", ViewMode::Stacked, (800.0, 1006.0), 50.0, 0.16),
            ("no room", ViewMode::SideBySide, (506.0, 800.0), 100.0, 0.5),
        ];
        for (name, mode, size, wanted, share) in cases {
            let got = Presentation::chat_share_for(mode, sized(size), wanted);
            assert!((got - share).abs() < 1e-6, "{name}: {got}");
        }
    }
}
