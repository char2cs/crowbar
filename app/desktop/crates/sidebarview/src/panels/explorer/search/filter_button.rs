use gpui::{
    App, ClickEvent, InteractiveElement, IntoElement, MouseButton, ParentElement, RenderOnce,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use ui::{ClickTarget as _, HoverFill, Icon, IconName, Surface, Theme, Tooltip, radius};

use crate::sidebar::ICON_MEDIUM;

const SIZE: f32 = 26.0;

pub(crate) type ClickHandler = Box<dyn Fn(&ClickEvent, &mut Window, &mut App) + 'static>;

#[derive(IntoElement)]
pub(crate) struct FilterButton {
    pub(crate) active: bool,
    pub(crate) on_click: ClickHandler,
}

impl RenderOnce for FilterButton {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let tint = [palette.foreground(), palette.pane_accent()]
            .get(usize::from(self.active))
            .copied()
            .unwrap_or(palette.foreground());
        let base = div()
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .size(px(SIZE))
            .rounded(radius::LG)
            .border_1()
            .border_color(palette.border())
            .cursor_pointer()
            .child(Icon::new(IconName::Funnel).size(ICON_MEDIUM).color(tint));
        let button = HoverFill::new("file-filter-button", palette.sidebar_element_hover())
            .apply(base, (window, cx))
            .on_mouse_down(MouseButton::Left, |_, window, _| window.prevent_default())
            .on_click(self.on_click)
            .click_target();
        Tooltip::new("file-filter-tip", "Filter Files", button)
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Context, Render, TestAppContext, point};

    use super::*;

    struct Host {
        clicks: Rc<Cell<u32>>,
    }

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let clicks = Rc::clone(&self.clicks);
            FilterButton {
                active: true,
                on_click: Box::new(move |_, _, _| clicks.set(clicks.get() + 1)),
            }
        }
    }

    #[gpui::test]
    fn a_filtering_funnel_is_drawn_in_the_accent_made_for_its_ground(cx: &mut TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui installs");
            Theme::app(cx).with_mode(ui::ThemeMode::Dark).install(cx);
        });
        let (_, cx) = cx.add_window_view(|_, _| Host {
            clicks: Rc::default(),
        });
        cx.run_until_parked();
        let (mark, inks) = cx.update(|window, cx| {
            let sprites = window.rendered_scene().monochrome_sprites.iter();
            let inks: Vec<_> = sprites.map(|sprite| sprite.color).collect();
            (
                Theme::of(window, cx).palette(Surface::Chrome).pane_accent(),
                inks,
            )
        });
        assert_eq!(inks, [mark]);
    }

    #[gpui::test]
    fn a_click_on_the_funnel_runs_the_handler(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let clicks = Rc::new(Cell::new(0));
        let shared = Rc::clone(&clicks);
        let (_, cx) = cx.add_window_view(|_, _| Host { clicks: shared });
        cx.simulate_click(point(px(4.0), px(4.0)), gpui::Modifiers::none());
        assert_eq!(clicks.get(), 1);
    }
}
