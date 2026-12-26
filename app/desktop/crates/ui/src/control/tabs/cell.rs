use gpui::prelude::FluentBuilder;
use gpui::{
    App, Div, ElementId, Entity, FontWeight, Hsla, InteractiveElement, IntoElement, MouseButton,
    ParentElement, RenderOnce, SharedString, Stateful, StatefulInteractiveElement, Styled, Window,
    div, px,
};

use crate::control::tabs::tab_item::TabItem;
use crate::control::tabs::tabs_style::TabsStyle;
use crate::foundation::ClickTarget as _;
use crate::foundation::Icon;
use crate::foundation::IconName;
use crate::foundation::IndexHandler;
use crate::foundation::Palette;
use crate::foundation::Pose;
use crate::foundation::Theme;
use crate::foundation::ToggleState;
use crate::foundation::design::tokens::space::spacing;
use crate::foundation::design::tokens::text::text_size;
use crate::foundation::focus_ring;
use crate::foundation::interaction::focus::modality::kept_focus::kept_focus;
use crate::foundation::motion::state::hover;
use crate::foundation::opaque_debug;

const DISABLED_OPACITY: f32 = 0.64;
const ICON_WITH_LABEL: f32 = 16.0;
const ICON_ALONE: f32 = 14.0;

#[derive(IntoElement)]
pub(crate) struct Cell {
    id: ElementId,
    item: TabItem,
    index: usize,
    selected: Pose,
    look: (TabsStyle, Palette),
    on_select: Option<IndexHandler>,
}

impl Cell {
    pub(crate) fn new(
        id: ElementId,
        item: TabItem,
        (style, palette): (TabsStyle, &Palette),
    ) -> Self {
        Self {
            id,
            item,
            index: 0,
            selected: Pose::Off,
            look: (style, *palette),
            on_select: None,
        }
    }

    pub(crate) fn at(
        mut self,
        index: usize,
        selected: Pose,
    ) -> Self {
        self.index = index;
        self.selected = selected;
        self
    }

    pub(crate) fn on_select(
        mut self,
        handler: Option<IndexHandler>,
    ) -> Self {
        self.on_select = handler;
        self
    }
}

impl Cell {
    fn frame(
        &self,
        color: Hsla,
        rung: Pose,
    ) -> Stateful<Div> {
        let (style, palette) = self.look;
        let frame = div()
            .id(self.id.clone())
            .relative()
            .flex()
            .flex_1()
            .min_w_0()
            .overflow_hidden()
            .items_center()
            .justify_center()
            .gap(px(style.icon_gap()))
            .h(px(style.tab_height()))
            .px(spacing::STEP_2)
            .rounded(style.tab_radius())
            .text_color(color)
            .text_size(text_size::SM)
            .font_weight(FontWeight::MEDIUM)
            .whitespace_nowrap();
        frame
            .when(rung == Pose::On, |d| d.shadow(focus_ring(&palette)))
            .on_mouse_down(MouseButton::Left, |_, window, _| window.prevent_default())
    }

    fn label_color(
        &self,
        hover_state: &Entity<ToggleState>,
        window: &mut Window,
        cx: &App,
    ) -> Hsla {
        let (style, palette) = self.look;
        if self.selected == Pose::On {
            return style.active_text(&palette);
        }
        let rest = style.rest_text(&palette);
        hover::color(hover_state, rest..palette.muted_foreground(), window, cx)
    }

    fn shown_icon(&self) -> Option<IconName> {
        if self.selected == Pose::On {
            return self.item.selected_icon;
        }
        self.item.icon
    }

    fn icon_size(&self) -> f32 {
        if self.item.label.is_some() {
            return ICON_WITH_LABEL;
        }
        ICON_ALONE
    }

    fn icon(
        &self,
        color: Hsla,
    ) -> Option<Icon> {
        let size = self.icon_size();
        self.shown_icon()
            .map(|icon| Icon::new(icon).color(color).size(px(size)))
    }
}

impl RenderOnce for Cell {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let selected = self.selected == Pose::On;
        let hover_state = hover::track(&self.id, Pose::Off, window, cx);
        let color = self.label_color(&hover_state, window, cx);
        let (index, disabled) = (self.index, self.item.disabled);
        let handler = self.on_select.clone().filter(|_| !selected && !disabled);
        let focus = kept_focus(&self.id, window, cx);
        let rung = Pose::from(crate::Modality::rings(&focus, window, cx));
        self.frame(color, rung)
            .font_family(Theme::of(window, cx).ui_family())
            .when(!disabled, |d| {
                d.cursor_pointer()
                    .track_focus(&focus)
                    .on_hover(hover::listener(&hover_state))
            })
            .when(disabled, |d| d.opacity(DISABLED_OPACITY))
            .children(self.icon(color))
            .children(self.item.label.map(label))
            .when_some(handler, move |d, handler| {
                d.on_click(move |_, window, cx| handler(index, window, cx))
            })
            .click_target()
    }
}

fn label(text: SharedString) -> Div {
    div()
        .min_w_0()
        .truncate()
        .debug_selector(|| "tab-label".into())
        .child(text)
}

opaque_debug!(Cell);

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext, point, px};

    use super::*;
    use crate::foundation::Surface;
    use crate::foundation::Theme;
    use crate::testing::test_support::probe::{measure, open};

    fn cell() -> super::Cell {
        let palette = Theme::default().palette(Surface::Window);
        super::Cell::new(
            ElementId::from("tab"),
            TabItem::icon(IconName::Gear, IconName::GearDuotone),
            (TabsStyle::Pill, &palette),
        )
    }

    #[gpui::test]
    fn height_follows_the_style(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| cell());
        assert!((f32::from(bounds.size.height) - 30.0).abs() < f32::EPSILON);
    }

    #[gpui::test]
    fn only_an_enabled_unselected_tab_reports_clicks(cx: &mut TestAppContext) {
        let clicked = Rc::new(Cell::new(0));
        let sink = Rc::clone(&clicked);
        let handler: IndexHandler = Rc::new(move |_, _, _| sink.set(sink.get() + 1));
        let cx = open(cx, move |_, _| {
            cell().at(3, Pose::Off).on_select(Some(Rc::clone(&handler)))
        });
        cx.simulate_click(point(px(10.0), px(10.0)), Modifiers::none());
        assert_eq!(clicked.get(), 1);
    }

    #[gpui::test]
    fn selected_tab_ignores_clicks(cx: &mut TestAppContext) {
        let clicked = Rc::new(Cell::new(0));
        let sink = Rc::clone(&clicked);
        let handler: IndexHandler = Rc::new(move |_, _, _| sink.set(sink.get() + 1));
        let cx = open(cx, move |_, _| {
            cell().at(0, Pose::On).on_select(Some(Rc::clone(&handler)))
        });
        cx.simulate_click(point(px(10.0), px(10.0)), Modifiers::none());
        assert_eq!(clicked.get(), 0);
    }
}
