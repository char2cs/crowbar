use gpui::{App, Context, Window, point, px};
use stage::{Motion, Slide, Spring};

use crate::code_page::CodePage;
use crate::workspace::tab::shown::Shown;

impl CodePage {
    pub(super) fn centre(
        &mut self,
        (shown, tabs): (&Shown, usize),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let wanted = (shown.clone(), tabs);
        if self.bar.centred.as_ref() != Some(&wanted) {
            self.bar.centred = Some(wanted);
            cx.on_next_frame(window, |page, _, cx| page.begin_centring(cx));
        }
        self.slide_tabs(window, cx);
    }

    fn begin_centring(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(target) = self.centred_offset() else {
            return;
        };
        let now = cx.background_executor().now();
        let from = f32::from(self.bar.scroll.offset().x);
        let mut slide = Slide::resting(from, Spring::Strip);
        slide.go(target, now, motion(cx));
        self.bar.slide = Some(slide);
        cx.notify();
    }

    fn centred_offset(&self) -> Option<f32> {
        let bar = self.bar.scroll.bounds();
        let (shown, tabs) = self.bar.centred.as_ref()?;
        let frames = self.bar.frames.borrow();
        let frame = match shown {
            Shown::Tab(pane) => frames.iter().find(|(tab, _)| tab == pane)?.1,
            Shown::NewTab => self.bar.scroll.bounds_for_item(tabs.checked_sub(1)?)?,
        };
        let from = self.bar.scroll.offset().x;
        let centred = from + bar.center().x - frame.center().x;
        let farthest = -self.bar.scroll.max_offset().x;
        Some(f32::from(centred.clamp(farthest, px(0.0))))
    }

    fn slide_tabs(
        &mut self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) {
        let Some(slide) = self.bar.slide else {
            return;
        };
        let now = cx.background_executor().now();
        self.bar
            .scroll
            .set_offset(point(px(slide.position(now)), px(0.0)));
        if slide.is_moving(now) {
            return window.request_animation_frame();
        }
        self.bar.slide = None;
    }
}

fn motion(cx: &App) -> Motion {
    if ui::Motion::of(cx).is_reduced() {
        return Motion::Reduced;
    }
    Motion::Full
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{Answer, Phase};

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_shown_tab_comes_to_the_middle(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for nth in 0..9 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        screen.come_to_rest();
        for name in ["file-5.rs", "file-4.rs"] {
            screen.show_tab(name);
            screen.come_to_rest();
            let frame = screen.frame_of(&format!("tab {name}"));
            let bar = screen.frame_of("new tab").x / 2.0;
            let middle = frame.x + frame.width / 2.0;
            assert!((middle - bar).abs() < 12.0, "{name}: {middle} of {bar}");
        }
    }

    #[gpui::test]
    fn the_shown_tab_comes_back_to_the_middle_once_a_carried_one_landed(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for nth in 0..9 {
            screen.open_file(&format!("file-{nth}.rs"));
        }
        screen.show_tab("file-4.rs");
        screen.come_to_rest();
        let middle = screen.frame_of("tab file-4.rs").x;
        let held = screen.held_at("tab file-4.rs").expect("a tab is held");
        for (onto, phase) in [
            ("file-4.rs", Phase::Began),
            ("file-5.rs", Phase::Moved),
            ("file-4.rs", Phase::Ended),
        ] {
            screen.carry(&held.id, &format!("tab {onto}"), phase);
        }
        screen.come_to_rest();
        let dropped = screen.frame_of("tab file-4.rs").x;
        assert!(dropped > middle + 40.0, "it stays while iOS drops it");
        screen.answer(&Answer::Landed);
        screen.come_to_rest();
        let landed = screen.frame_of("tab file-4.rs").x;
        assert!((landed - middle).abs() < 2.0, "{landed} of {middle}");
    }
}
