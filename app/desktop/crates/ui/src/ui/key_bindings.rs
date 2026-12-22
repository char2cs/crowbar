use gpui::App;

pub(crate) fn bind_keys(cx: &mut App) {
    cx.bind_keys(crate::display::floating::dialog_bindings());
    cx.bind_keys(crate::control::text_input_bindings());
    cx.bind_keys(crate::control::text_area_bindings());
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn the_dialog_and_both_text_fields_get_their_keys(cx: &mut TestAppContext) {
        const CASES: [&str; 3] = [
            "ui_dialog::CloseDialog",
            "ui_text_input::Submit",
            "ui_text_area::Newline",
        ];
        cx.update(bind_keys);
        let keymap = cx.update(|cx| cx.key_bindings());
        for action in CASES {
            let keymap = keymap.borrow();
            let bound = keymap
                .bindings()
                .any(|binding| binding.action().name() == action);
            assert!(bound, "{action}");
        }
    }
}
