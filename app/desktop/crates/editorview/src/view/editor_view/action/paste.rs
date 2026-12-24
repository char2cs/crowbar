use gpui::{App, ClipboardItem, Entity, Focusable as _, Window};
use gpui_kit::component::input::EditorState;

use crate::document::fold_breaks;

pub(crate) fn fold_clipboard(
    writable: Option<&Entity<EditorState>>,
    clipboard: &ClipboardItem,
    (window, cx): (&mut Window, &mut App),
) -> bool {
    if !writable.is_some_and(|state| state.focus_handle(cx).is_focused(window)) {
        return false;
    }
    let Some(text) = clipboard.text().filter(|text| text.contains('\r')) else {
        return false;
    };
    cx.write_to_clipboard(ClipboardItem::new_string(fold_breaks(&text)));
    let kept = clipboard.clone();
    cx.defer(move |cx| cx.write_to_clipboard(kept));
    false
}

#[cfg(test)]
mod tests {
    use gpui::{ClipboardItem, Focusable as _, TestAppContext};

    use crate::Access;
    use crate::view::editor_view::test_support::{document_of, opened, press};

    const OVER: &str = "@input::SelectAll @input::Paste";
    const UNDONE: &str = "@input::SelectAll @input::Paste @input::Undo";
    const REDONE: &str = "@input::SelectAll @input::Paste @input::Undo @input::Redo";

    #[gpui::test]
    fn pasted_breaks_take_the_file_s_own(cx: &mut TestAppContext) {
        let cases = [
            ("a\nb\n", OVER, "a\r\nb\r\n", "a\nb\n", false),
            ("a\r\nb\r\n", OVER, "a\nb\n", "a\r\nb\r\n", false),
            ("a\r\nb\r\n", OVER, "a\rb\r", "a\r\nb\r\n", false),
            ("a\nb\r\n", "@input::Paste", "x\r\ny", "x\nya\nb\r\n", true),
            ("one", "@input::Paste", "x\ry", "x\nyone", true),
            ("a\nb\n", UNDONE, "c\r\n", "a\nb\n", false),
            ("a\nb\n", REDONE, "c\r\n", "c\n", true),
        ];
        for (disk, keys, clipboard, written, dirty) in cases {
            let (view, window) = opened((disk, None), Access::Editable, cx);
            let document = document_of(&view, window);
            window.update(|window, cx| window.focus(&view.read(cx).focus_handle(cx), cx));
            window.write_to_clipboard(ClipboardItem::new_string(clipboard.to_owned()));
            press(keys, window);
            let shown = window.read(|cx| (view.read(cx).text(cx), document.read(cx).is_dirty(cx)));
            assert_eq!(shown, (written.to_owned(), dirty), "{disk:?} {clipboard:?}");
        }
    }

    #[gpui::test]
    fn each_caret_takes_its_own_line_and_the_clipboard_is_kept(cx: &mut TestAppContext) {
        for (disk, clipboard) in [("a\nb\n", "x\r\ny"), ("a\r\nb\r\n", "x\ry")] {
            let (view, window) = opened((disk, None), Access::Editable, cx);
            window.update(|window, cx| window.focus(&view.read(cx).focus_handle(cx), cx));
            view.update(window, |view, cx| view.select_all_of(&[0..0, 2..2], cx));
            window.write_to_clipboard(ClipboardItem::new_string(clipboard.to_owned()));
            press("@input::Paste", window);
            let written = window.read(|cx| view.read(cx).text(cx));
            assert_eq!(
                written,
                disk.replace('a', "xa").replace('b', "yb"),
                "{clipboard:?}"
            );
            let kept = window.read(|cx| cx.read_from_clipboard().and_then(|item| item.text()));
            assert_eq!(kept.as_deref(), Some(clipboard), "{disk:?}");
        }
    }

    #[gpui::test]
    fn a_read_only_text_takes_no_paste(cx: &mut TestAppContext) {
        let (view, window) = opened(("a\n", None), Access::ReadOnly, cx);
        window.update(|window, cx| window.focus(&view.read(cx).focus_handle(cx), cx));
        window.write_to_clipboard(ClipboardItem::new_string("x\r\n".to_owned()));
        press("@input::Paste", window);
        assert_eq!(window.read(|cx| view.read(cx).text(cx)), "a\n");
    }
}
