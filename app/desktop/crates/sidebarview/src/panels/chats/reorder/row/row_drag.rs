use gpui::prelude::FluentBuilder;
use gpui::{App, Div, ParentElement, Stateful, Styled, Window, canvas, div, px};
use sidebar::{DropMode, RowId};
use ui::{Palette, Theme, ThemeMode, radius, shadow};

use crate::panels::chats::row_elements::RowBounds;

const SOURCE_OPACITY: f32 = 0.4;
const GHOST_SHADOW: f32 = 0.15;

#[derive(Debug, Clone, Copy, Default, PartialEq)]
pub(crate) struct RowDrag {
    pub(crate) lifted: bool,
    pub(crate) mode: Option<DropMode>,
    pub(crate) ghost: Option<f32>,
}

impl RowDrag {
    pub(crate) fn lifted(width: f32) -> Self {
        Self {
            ghost: Some(width),
            ..Self::default()
        }
    }

    pub(crate) fn theme(
        self,
        window: &Window,
        cx: &App,
    ) -> Theme {
        let theme = Theme::of(window, cx);
        match self.ghost {
            Some(_) => theme.with_mode(ThemeMode::Light),
            None => theme,
        }
    }

    pub(crate) fn style(
        self,
        shell: Stateful<Div>,
        palette: &Palette,
    ) -> Stateful<Div> {
        shell
            .when(self.lifted, |d| d.opacity(SOURCE_OPACITY))
            .when(self.mode == Some(DropMode::Into), |d| {
                d.bg(palette.sidebar_drop_nest())
                    .border_color(palette.sidebar_drop_nest_edge())
            })
            .when_some(self.ghost, |d, width| lift(d, width, palette))
    }
}

fn lift(
    shell: Stateful<Div>,
    width: f32,
    palette: &Palette,
) -> Stateful<Div> {
    let highlight = div()
        .absolute()
        .top_0()
        .left(radius::LG)
        .right(radius::LG)
        .h(px(1.0))
        .bg(palette.elevated_highlight());
    shell
        .m_0()
        .w(px(width))
        .bg(palette.control_surface())
        .border_color(palette.border())
        .shadow(shadow::md(GHOST_SHADOW))
        .text_color(palette.control_foreground())
        .child(highlight)
}

pub(crate) fn tracked(
    shell: Stateful<Div>,
    row: &RowId,
    bounds: &RowBounds,
) -> Stateful<Div> {
    let (row, bounds) = (row.clone(), bounds.clone());
    let probe = canvas(move |at, _, _| bounds.record(&row, at), |_, (), _, _| {})
        .absolute()
        .inset(-ui::stroke::HAIRLINE);
    shell.child(probe)
}

#[cfg(test)]
mod tests {
    use ui::ThemeMode;

    use super::*;

    fn mode_of(
        drag: RowDrag,
        window: &mut gpui::VisualTestContext,
    ) -> ThemeMode {
        window.update(|window, cx| drag.theme(window, cx).mode())
    }

    #[gpui::test]
    fn the_ghost_is_painted_from_the_light_theme_in_every_mode(cx: &mut gpui::TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui installs");
            Theme::app(cx).with_mode(ThemeMode::Dark).install(cx);
        });
        let window = cx.add_empty_window();
        assert_eq!(
            mode_of(RowDrag::lifted(1.0), window),
            ThemeMode::Light,
            "ghost"
        );
        assert_eq!(mode_of(RowDrag::default(), window), ThemeMode::Dark, "row");
    }
}
