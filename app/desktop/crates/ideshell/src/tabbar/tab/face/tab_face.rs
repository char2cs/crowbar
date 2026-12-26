use gpui::prelude::FluentBuilder as _;
use gpui::{
    Div, ElementId, FontWeight, InteractiveElement, IntoElement, ParentElement, SharedString,
    Stateful, Styled, div, px,
};
use ui::text_size;
use ui::{Palette, Surface, Theme};

use crate::tabbar::look::tab_keep::TabKeep;
use crate::tabbar::look::tab_look::TabLook;
use crate::tabbar::tab::end::tab_end::TabEnd;
use crate::tabbar::tab::face::tab_glyph::tab_glyph;
use crate::tabbar::tab::face::tab_trail::after_label;
use crate::tabbar::tab::marks::Marks;
use crate::tabbar::tab::tab_frame::{HEIGHT, group_of};
use crate::tabbar::tab::tab_state::TabState;

const MAX_WIDTH: f32 = 200.0;
const PAD_LEFT: f32 = 9.0;
const PAD_RIGHT: f32 = 24.0;
const GAP: f32 = 6.0;
const LABEL_SIZE: f32 = 13.0;

#[derive(Clone)]
pub(crate) struct TabFace {
    pub(crate) look: TabLook,
    pub(crate) state: TabState,
    pub(crate) end: TabEnd,
    pub(crate) marks: Marks,
}

impl TabFace {
    pub(crate) fn frame(
        &self,
        name: &str,
        end: impl IntoElement,
        theme: &Theme,
    ) -> Stateful<Div> {
        let palette = &theme.palette(Surface::Window);
        frame(name, self.state, palette)
            .when(self.marks.unsaved, |tab| {
                tab.border_color(palette.pane_accent())
            })
            .when(self.marks.ringed, |tab| tab.shadow(ui::focus_ring(palette)))
            .font_family(theme.ui_family())
            .child(tab_glyph(
                self.look.icon,
                self.look.artwork.clone(),
                palette.muted_foreground(),
            ))
            .child(label_of(&self.look))
            .children(after_label(&self.look, self.state, palette))
            .child(end)
    }
}

fn frame(
    name: &str,
    state: TabState,
    palette: &Palette,
) -> Stateful<Div> {
    let selector = format!("strip-tab-frame-{name}");
    div()
        .id(ElementId::from(SharedString::from(format!("strip-{name}"))))
        .group(group_of(name))
        .debug_selector(move || selector)
        .relative()
        .flex()
        .items_center()
        .gap(px(GAP))
        .h(px(HEIGHT))
        .max_w(px(MAX_WIDTH))
        .pl(px(PAD_LEFT))
        .pr(px(PAD_RIGHT))
        .rounded(ui::radius::MD)
        .border_1()
        .border_color(gpui::transparent_black())
        .bg(state.fill(palette))
        .text_color(state.ink(palette))
        .text_size(text_size::of(LABEL_SIZE))
        .font_weight(FontWeight::MEDIUM)
        .whitespace_nowrap()
}

fn label_of(look: &TabLook) -> Div {
    div()
        .min_w_0()
        .overflow_hidden()
        .text_ellipsis()
        .when(look.keep == TabKeep::Preview, Styled::italic)
        .child(look.label.clone())
}

#[cfg(test)]
mod tests {
    use gpui::{Context, Render, TestAppContext, Window};
    use ui::Motion;

    use super::*;

    struct Faced(SharedString);

    impl Render for Faced {
        fn render(
            &mut self,
            window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let marks = Marks {
                unsaved: false,
                ringed: false,
            };
            let face = TabFace {
                look: TabLook::plain(self.0.clone()),
                state: TabState::Active,
                end: TabEnd::Close,
                marks,
            };
            div()
                .flex()
                .child(face.frame("a", div(), &Theme::of(window, cx)))
        }
    }

    #[gpui::test]
    fn a_face_is_thirty_pixels_tall_and_stops_growing_at_two_hundred(cx: &mut TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            Theme::default().install(cx);
            cx.set_global(Motion::default());
        });
        for label in ["a.rs", &"n".repeat(400)] {
            let label = SharedString::from(label.to_owned());
            let (_, window) = cx.add_window_view(move |_, _| Faced(label));
            window.run_until_parked();
            let size = window
                .debug_bounds("strip-tab-frame-a")
                .map(|bounds| bounds.size);
            let size = size.unwrap_or_default();
            assert_eq!(size.height, px(HEIGHT), "{size:?}");
            assert!(size.width <= px(MAX_WIDTH), "{size:?}");
        }
    }
}
