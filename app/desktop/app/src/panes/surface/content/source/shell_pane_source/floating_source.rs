use std::rc::Rc;

use gpui::{AnyElement, AnyView, App, SharedString, Window};
use layout::TabId;
use protocol::PaneId;

use super::ShellPaneSource;

pub(crate) struct FloatingSource(pub(crate) Rc<ShellPaneSource>);

impl layoutview::PaneContent for FloatingSource {
    fn content(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        self.0.content(pane, window, cx)
    }

    fn is_native(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.0.is_native(pane)
    }

    fn empty_editor(
        &self,
        chat: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        self.0.empty_editor(chat, window, cx)
    }
}

impl layoutview::PaneChrome for FloatingSource {
    fn chrome_height(
        &self,
        pane: &PaneId,
    ) -> f32 {
        self.0.chrome_height(pane)
    }

    fn chrome(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> Option<AnyView> {
        self.0.chrome(pane, window, cx)
    }
}

impl ideshell::TabLooks for FloatingSource {
    fn tab_look(
        &self,
        instance: &layout::PaneInstance,
    ) -> ideshell::TabLook {
        self.0.tab_look(instance)
    }
}

impl layoutview::PaneDetach for FloatingSource {
    fn label(
        &self,
        pane: &PaneId,
    ) -> SharedString {
        self.0.label(pane)
    }

    fn preview(
        &self,
        _pane: &PaneId,
        _cx: &App,
    ) -> Option<AnyElement> {
        None
    }

    fn fresh_tab(
        &self,
        pane: &PaneId,
    ) -> (TabId, String) {
        self.0.fresh_tab(pane)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Empty, IntoElement as _, TestAppContext};
    use layoutview::{PaneChrome as _, PaneDetach as _};

    use super::*;
    use crate::system::test_support::idle_source;

    #[gpui::test]
    fn a_floating_window_joins_no_strip_and_previews_no_drag(cx: &mut TestAppContext) {
        let previews: crate::panes::surface::content::source::shell_pane_source::PanePreviews =
            Rc::new(|_, _| Some(Empty.into_any_element()));
        let shared = Rc::new(idle_source().previewing(previews));
        let floating = FloatingSource(Rc::clone(&shared));
        let pane = PaneId::new("p1").unwrap();
        cx.update(|cx| {
            assert!(
                shared.preview(&pane, cx).is_some(),
                "the main window previews"
            );
            assert!(
                floating.preview(&pane, cx).is_none(),
                "a floating one does not"
            );
            assert_eq!(floating.joined_corners(cx), (0.0, 0.0), "no strip to join");
        });
    }
}
