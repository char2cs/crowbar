pub(crate) mod along;
pub(crate) mod face;
pub(crate) mod sight;
pub(crate) mod sights;
pub(crate) mod thing;
pub(crate) mod tile;
pub(crate) mod turns;

use std::rc::Rc;

use gpui::{App, Hsla, Pixels, Rems, SharedString, TextRun, Window, WindowTextSystem, font, px};
use slotview::Tone;
use ui::{Palette, Surface, Theme, text_size};

use crate::look::along::along;
use crate::look::turns::Turns;

const PLAIN_REM: f32 = 16.0;
const PRESSED: f32 = 0.09;
const MARKED: f32 = 0.11;

#[derive(Clone)]
pub(crate) struct Look {
    pub(crate) palette: Palette,
    pub(crate) text: &'static str,
    pub(crate) heading: &'static str,
    pub(crate) mono: &'static str,
    pub(crate) scale: f32,
    pub(crate) turns: Turns,
    letters: Rc<WindowTextSystem>,
}

impl Look {
    pub(crate) fn of(
        window: &Window,
        cx: &App,
        turns: Turns,
    ) -> Self {
        let theme = Theme::of(window, cx);
        Self {
            palette: theme.palette(Surface::Chrome),
            text: theme.ui_family(),
            heading: theme.heading_family(),
            mono: theme.mono_family(),
            scale: f32::from(window.rem_size()) / PLAIN_REM,
            turns,
            letters: Rc::clone(window.text_system()),
        }
    }

    pub(crate) fn points(
        &self,
        count: f32,
    ) -> Pixels {
        px(count * self.scale)
    }

    pub(crate) fn lines(
        &self,
        text: &str,
        (size, room): (f32, f32),
    ) -> f32 {
        let run = TextRun {
            len: text.len(),
            font: font(self.text),
            color: self.quiet(),
            background_color: None,
            underline: None,
            strikethrough: None,
        };
        let size = Self::size(size).to_pixels(px(PLAIN_REM * self.scale));
        let text = SharedString::from(text.to_owned());
        let shaped = self
            .letters
            .shape_text(text, size, &[run], Some(px(room)), None);
        let counted = shaped.map(|shaped| {
            let lines = shaped.iter().map(|line| line.wrap_boundaries().len() + 1);
            along(lines.sum())
        });
        counted.unwrap_or_else(|error| {
            tracing::warn!(%error, "a text could not be measured");
            1.0
        })
    }

    pub(crate) fn size(count: f32) -> Rems {
        text_size::of(count)
    }

    pub(crate) fn ink(&self) -> Hsla {
        self.palette.foreground()
    }

    pub(crate) fn quiet(&self) -> Hsla {
        self.palette.muted_foreground()
    }

    pub(crate) fn pressed(&self) -> Hsla {
        self.ink().opacity(PRESSED)
    }

    pub(crate) fn marked(
        &self,
        share: f32,
    ) -> Hsla {
        self.ink().opacity(MARKED * share.clamp(0.0, 1.0))
    }

    pub(crate) fn tone(
        &self,
        tone: Tone,
    ) -> Hsla {
        match tone {
            Tone::Neutral => self.palette.foreground(),
            Tone::Muted => self.palette.muted_foreground(),
            Tone::Positive => self.palette.success(),
            Tone::Negative => self.palette.destructive(),
            Tone::Warning => self.palette.warning(),
            Tone::Accent => self.palette.pane_accent(),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::TestAppContext;
    use ui::{Motion, Rotation};

    use super::*;

    fn still() -> Turns {
        let now = Instant::now();
        Turns::new(Rotation::new(now), now, Motion::default())
    }

    #[gpui::test]
    fn it_grows_with_the_persons_text_size(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        for (rem, wanted) in [(PLAIN_REM, 44.0), (PLAIN_REM * 2.0, 88.0)] {
            cx.update(|window, _| window.set_rem_size(px(rem)));
            let points = cx.update(|window, cx| Look::of(window, cx, still()).points(44.0));
            assert_eq!(points, px(wanted));
        }
    }

    #[gpui::test]
    fn what_was_added_and_what_was_removed_differ_in_color(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        let look = cx.update(|window, cx| Look::of(window, cx, still()));
        assert_ne!(look.tone(Tone::Positive), look.tone(Tone::Negative));
        assert_eq!(look.tone(Tone::Neutral), look.ink());
        assert_eq!(look.tone(Tone::Muted), look.quiet());
        assert!(look.marked(0.0).a <= 0.0 && look.marked(1.0).a > look.pressed().a);
    }
}
