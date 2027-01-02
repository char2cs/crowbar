use gpui::prelude::FluentBuilder as _;
use gpui::{AnyElement, Context, IntoElement, ParentElement, Render, Styled, Window, div, px};
use ui::{Button, ButtonVariant, IconName, PartRole, PartState, ReadPart, Surface, Theme, Tooltip};

use crate::browser_bar::BrowserBar;
use crate::event::Event;
use crate::progress::Progress;

const PICK_TIP: &str = "Pick element (copy pointer)";
const BACK: &str = "browser-back";
const FORWARD: &str = "browser-forward";
const RELOAD: &str = "browser-reload";
const PICK: &str = "browser-pick";
const ADDRESS: &str = "browser-address";
const LOADING: &str = "Loading";
const STEPS: usize = 3;
const BAR_PADDING: f32 = 8.0;
const BAR_GAP: f32 = 4.0;

impl BrowserBar {
    fn step(
        &self,
        (id, icon): (&'static str, IconName),
        event: Event,
        cx: &Context<'_, Self>,
    ) -> Button {
        Button::icon_only(id, icon)
            .size(self.form.button())
            .on(Surface::Window)
            .on_click(cx.listener(move |_, _, _, cx| cx.emit(event.clone())))
            .when(self.address.is_empty(), Button::disabled)
    }

    fn told(
        &self,
        id: &'static str,
        label: &'static str,
    ) -> ReadPart {
        let is_off = self.address.is_empty();
        ReadPart::button(id, label).in_state(is_off.then_some(PartState::Disabled))
    }

    fn steps(
        &self,
        cx: &Context<'_, Self>,
    ) -> [AnyElement; STEPS] {
        let back = self.step((BACK, IconName::ArrowLeft), Event::Back, cx);
        let forward = self.step((FORWARD, IconName::ArrowRight), Event::Forward, cx);
        let is_loading = self.progress == Progress::Loading;
        let reload = self
            .step((RELOAD, IconName::ArrowClockwise), Event::Reload, cx)
            .when(is_loading, Button::loading);
        let loads = is_loading.then_some(LOADING);
        [
            self.form.told(back, self.told(BACK, "Back")),
            self.form.told(forward, self.told(FORWARD, "Forward")),
            self.form
                .told(reload, self.told(RELOAD, "Reload").valued(loads)),
        ]
    }

    fn field(
        &self,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let typed = self.input.read(cx).text().to_owned();
        let part = ReadPart::new(ADDRESS, "Address", PartRole::Field);
        self.form.told(self.input.clone(), part.valued(Some(typed)))
    }
}

impl Render for BrowserBar {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.follow_field(window, cx);
        let pick = self.form.picks().then(|| {
            let pick = self
                .step((PICK, IconName::Crosshair), Event::TogglePick, cx)
                .when(self.picking, |pick| pick.variant(ButtonVariant::Secondary));
            Tooltip::new("browser-pick-tip", PICK_TIP, pick)
        });
        let palette = Theme::of(window, cx).palette(Surface::Window);
        div()
            .flex()
            .flex_row()
            .items_center()
            .size_full()
            .px(px(BAR_PADDING))
            .gap(px(BAR_GAP))
            .border_b_1()
            .border_color(palette.border())
            .bg(palette.background())
            .children(self.steps(cx))
            .children(pick)
            .child(div().flex_1().child(self.field(cx)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext};
    use ui::Readout;

    use super::*;

    fn read(
        cx: &mut VisualTestContext,
        id: &str,
    ) -> Option<ReadPart> {
        let parts = cx.update(Readout::of);
        parts.into_iter().find(|part| part.id == id)
    }

    #[gpui::test]
    fn a_finger_s_bar_is_read_out_with_its_progress(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (bar, cx) = cx.add_window_view(|_, cx| BrowserBar::for_touch(cx));
        bar.update(cx, |bar, cx| bar.set_address("a.test", cx));
        for (progress, said) in [
            (Progress::Loading, Some(LOADING)),
            (Progress::Resting, None),
        ] {
            bar.update(cx, |bar, cx| bar.set_progress(progress, cx));
            let reload = read(cx, RELOAD).unwrap();
            assert_eq!(reload.value.as_deref(), said, "{progress:?}");
        }
        for id in [BACK, FORWARD, ADDRESS] {
            assert!(read(cx, id).is_some(), "{id}");
        }
    }
}
