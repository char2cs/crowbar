use crate::Settings;
use crate::view::editor_view::EditorView;
use gpui::{Context, Focusable as _, Window};

impl EditorView {
    pub(crate) fn follow_window(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.window.moved(window) {
            return;
        }
        let focus = self.state.read(cx).focus_handle(cx);
        let held = vec![
            cx.observe_global_in::<Settings>(window, Self::follow_settings),
            cx.on_focus(&focus, window, Self::blink_here),
            cx.observe_window_activation(window, Self::blink_here),
        ];
        self.window.hold(window, held);
    }

    fn blink_here(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let state = self.state.clone();
        let focused = state.read(cx).focus_handle(cx).is_focused(window);
        if focused && window.is_window_active() {
            state.update(cx, |state, cx| state.focus(window, cx));
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::document::Document;
    use crate::view::editor_view::EditorView;
    use crate::view::editor_view::test_support::document_opening;
    use crate::{Access, Opening, Settings};
    use gpui::{
        AppContext as _, Context, Entity, Focusable as _, IntoElement, ParentElement as _, Render,
        Styled as _, TestAppContext, VisualTestContext, Window, WindowHandle, div, px,
    };

    const IDLE: std::time::Duration = std::time::Duration::from_secs(2);

    struct Host(Option<Entity<EditorView>>);

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().size_full().children(self.0.clone())
        }
    }

    fn born_elsewhere(cx: &mut TestAppContext) -> (Entity<EditorView>, VisualTestContext) {
        cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
        cx.update(crate::init);
        let mut view = None;
        let opening = Opening {
            line: None,
            access: Access::Editable,
        };
        let text = "one\ntwo\nthree\n";
        let first = cx.add_window(|window, cx| {
            let document = cx.new(|cx| Document::new(document_opening("a.ts", text), None, cx));
            let editor = cx.new(|cx| EditorView::new(document, opening, window, cx));
            view = Some(editor.clone());
            Host(Some(editor))
        });
        let view = view.expect("an editor");
        let held = view.clone();
        let second: WindowHandle<Host> = cx.add_window(move |_, _| Host(Some(held)));
        let closed = first.update(cx, |_, window, _| window.remove_window());
        closed.unwrap_or_else(|error| panic!("{error}"));
        let mut here = VisualTestContext::from_window(second.into(), cx);
        here.update(|window, cx| {
            window.activate_window();
            window.focus(&view.focus_handle(cx), cx);
        });
        here.run_until_parked();
        assert_eq!(
            here.update(|_, cx| cx.windows().len()),
            1,
            "the first window closed"
        );
        (view, here)
    }

    fn notified_while_idle(
        view: &Entity<EditorView>,
        here: &mut VisualTestContext,
    ) -> usize {
        let state = view.read_with(here, |view, _| view.state.clone());
        let count = std::rc::Rc::new(std::cell::Cell::new(0));
        let seen = std::rc::Rc::clone(&count);
        let watching =
            here.update(|_, cx| cx.observe(&state, move |_, _| seen.set(seen.get() + 1)));
        here.executor().advance_clock(IDLE);
        here.run_until_parked();
        drop(watching);
        count.get()
    }

    #[gpui::test]
    fn an_editor_focused_in_the_window_it_moved_to_blinks_its_caret_there(cx: &mut TestAppContext) {
        let (view, mut here) = born_elsewhere(cx);
        assert!(
            notified_while_idle(&view, &mut here) > 0,
            "the caret blinks"
        );
    }

    #[gpui::test]
    fn an_editor_follows_settings_after_the_window_it_was_made_in_closed(cx: &mut TestAppContext) {
        let (view, mut here) = born_elsewhere(cx);
        let row = |here: &mut VisualTestContext| {
            here.run_until_parked();
            here.read(|cx| view.read(cx).state.read(cx).cursor_layout())
                .map(|(_, row)| row)
        };
        let bigger = Settings {
            font_size: 18.0,
            line_height: 1.5,
            ..Settings::default()
        };
        here.update(|_, cx| bigger.install(cx));
        assert_eq!(row(&mut here), Some(px(27.0)), "18px at 1.5");
    }
}
