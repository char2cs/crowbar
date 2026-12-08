mod footer;
mod header;
mod label_visibility;
mod mark_view;
mod mode_bar;
pub(crate) mod overview;
mod sidebar_menu;
pub(crate) mod space_icon;
pub(crate) mod space_slide;
mod swipe_input;
mod window_ground;

pub(crate) use mark_view::{SPACE_TILE, mark_view, repo_mark_view};
pub(crate) use overview::{BUTTON_GLYPH, host_icon};
pub(crate) use space_icon::IconEditor;
pub use space_slide::SpaceBlend;

use gpui::{
    AnyElement, Context, Div, Hsla, InteractiveElement, IntoElement, MouseButton, ParentElement,
    Pixels, Point, Styled, Window, div, px,
};

use sidebar::Mode;
use ui::{Surface, Theme};

use crate::column::overview::Overview;
use crate::sidebar::Sidebar;
use crate::sidebar::{READOUT_HEIGHT, ReadoutRoom, SPACE_MD, SPACE_SM};

impl Sidebar {
    pub(crate) fn body(
        &mut self,
        (width, ground): (f32, Hsla),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let family = Theme::of(window, cx).ui_family();
        let header = self.header(window, cx);
        let middle = self.tree_view((width, ground), window, cx);
        let room = (self.readout_room == ReadoutRoom::Reserved).then(readout_room);
        let footer = self.footer(window, cx);
        let swipe = self
            .scope
            .is_window_wide()
            .then(|| self.swipe_input(cx).into_any_element());
        let ask = cx.listener(|this, at: &Point<Pixels>, window, cx| {
            this.open_sidebar_menu(*at, window, cx);
        });
        let column = div()
            .flex()
            .flex_col()
            .relative()
            .w(px(width))
            .h_full()
            .flex_none()
            .overflow_hidden()
            .text_color(palette.foreground())
            .font_family(family)
            .child(header)
            .child(middle)
            .children(room)
            .child(footer)
            .children(swipe)
            .children(self.toast_layer(cx));
        let column = self.keyed_to_overview(column, cx);
        let column = Self::window_ground(column, cx);
        ui::on_context_click(column, move |at, window, cx| ask(&at, window, cx)).into_any_element()
    }

    fn keyed_to_overview(
        &self,
        column: Div,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let Some(overview) = self.overview.as_ref() else {
            return column;
        };
        column
            .track_focus(overview.focus())
            .on_key_down(cx.listener(Self::overview_key))
    }

    fn tree_view(
        &mut self,
        (width, ground): (f32, Hsla),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let creating = self.create_space_panel(ground, window, cx);
        let creating = creating.filter(|_| !self.is_overview_open());
        if creating.is_none() && self.overview.is_some() {
            return self.overview_view((width, ground), window, cx);
        }
        let shown = self.scope.shown(self.mode, self.data.focus());
        match (creating, shown) {
            (Some(creating), _) => self.under_modes(creating, width, (window, cx)),
            (None, Mode::Chats) => self.chats_view(width, window, cx),
            (None, mode) => {
                let panel = self.mode_panel((mode, ground), window, cx);
                self.under_modes(panel, width, (window, cx))
            },
        }
    }

    pub(crate) fn mode_panel(
        &mut self,
        (mode, ground): (Mode, Hsla),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        if mode == Mode::Files {
            return own_menus(self.files_panel(ground, window, cx));
        }
        own_menus(self.changes_panel(window, cx))
    }

    pub(crate) fn under_modes(
        &mut self,
        panel: AnyElement,
        width: f32,
        (window, cx): (&Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        div()
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .child(self.mode_slot(width, window, cx))
            .child(div().flex_1().min_h_0().child(panel))
            .into_any_element()
    }

    pub(crate) fn mode_slot(
        &mut self,
        width: f32,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let bar = self.mode_bar(width, cx);
        let query = self.overview.as_ref().and_then(Overview::search_query);
        let Some((shares, query)) = self.overview_shares().zip(query) else {
            return bar;
        };
        let drop = self.overview.as_ref().map_or(0.0, Overview::find_drop);
        let field = div()
            .absolute()
            .top(SPACE_SM + px(drop))
            .left(SPACE_MD)
            .right(SPACE_MD)
            .opacity(shares.find_alpha())
            .occlude()
            .child(Self::search_field(&query, window, cx));
        div()
            .relative()
            .flex_none()
            .child(div().opacity(shares.modes_alpha()).child(bar))
            .child(field)
            .into_any_element()
    }
}

fn own_menus(panel: AnyElement) -> AnyElement {
    div()
        .size_full()
        .on_mouse_down(MouseButton::Right, |_, _, cx| cx.stop_propagation())
        .on_mouse_up(MouseButton::Right, |_, _, cx| cx.stop_propagation())
        .child(panel)
        .into_any_element()
}

fn readout_room() -> Div {
    div()
        .debug_selector(|| "sidebar-readout-room".into())
        .flex_none()
        .h(px(READOUT_HEIGHT))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_column_follows_the_shown_mode(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        for mode in [Mode::Files, Mode::Changes, Mode::Chats] {
            sidebar.update(cx, |this, cx| this.set_mode(mode, cx));
            cx.run_until_parked();
            assert_eq!(sidebar.read_with(cx, |this, _| this.mode), mode);
        }
    }
}
