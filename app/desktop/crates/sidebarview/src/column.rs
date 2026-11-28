mod footer;
mod header;
mod label_visibility;
mod mark_view;
mod mode_bar;
mod sidebar_menu;
pub(crate) mod space_icon;
pub(crate) mod space_list;
pub(crate) mod space_slide;
mod swipe_input;

pub(crate) use mark_view::{SPACE_TILE, mark_view, repo_mark_view};
pub(crate) use space_icon::IconEditor;
pub(crate) use space_list::host_icon;
pub use space_slide::SpaceBlend;

use gpui::{
    AnyElement, Context, Div, Hsla, InteractiveElement, IntoElement, MouseButton, ParentElement,
    Pixels, Point, Styled, Window, div, px,
};

use sidebar::Mode;
use ui::{Surface, Theme};

use crate::sidebar::Sidebar;
use crate::sidebar::{READOUT_HEIGHT, ReadoutRoom};

impl Sidebar {
    pub(crate) fn body(
        &mut self,
        (width, ground): (f32, Hsla),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = Theme::of(cx).palette(Surface::Chrome);
        let family = Theme::of(cx).ui_family();
        let header = self.header(window, cx);
        let middle = match self.space_list_view(window, cx) {
            Some(list) => list,
            None => self.tree_view((width, ground), window, cx),
        };
        let room = (self.readout_room == ReadoutRoom::Reserved).then(readout_room);
        let footer = self.foot(window, cx);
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
            .child(self.swipe_input(cx))
            .children(self.toast_layer(cx));
        ui::on_context_click(column, move |at, window, cx| ask(&at, window, cx)).into_any_element()
    }

    fn foot(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        if self.space_list.is_some() {
            return self.host_bar(window, cx);
        }
        self.footer(cx)
    }

    fn tree_view(
        &mut self,
        (width, ground): (f32, Hsla),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let shown = self.mode.shown(self.data.focus());
        let content = match (self.create_space_panel(ground, cx), shown) {
            (Some(creating), _) => self.under_modes(creating, width, cx),
            (None, Mode::Chats) => self.chats_view(width, window, cx),
            (None, Mode::Files) => {
                let files = self.files_panel(ground, window, cx);
                self.under_modes(own_menus(files), width, cx)
            },
            (None, Mode::Changes) => {
                let changes = self.changes_panel(cx);
                self.under_modes(own_menus(changes), width, cx)
            },
        };
        self.returning(window, cx)
            .debug_selector(|| "sidebar-tree".into())
            .child(content)
            .into_any_element()
    }

    pub(crate) fn under_modes(
        &mut self,
        panel: AnyElement,
        width: f32,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        div()
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .child(self.mode_bar(width, cx))
            .child(div().flex_1().min_h_0().child(panel))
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
