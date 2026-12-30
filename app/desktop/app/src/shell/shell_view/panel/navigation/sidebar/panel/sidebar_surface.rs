use layout::EDITOR;
use sidebar::Mode;

use crate::panes::surface::kinds::core::core_panes::CHAT;

pub(crate) fn surface_of(type_id: &str) -> Option<Mode> {
    match type_id {
        EDITOR => Some(Mode::Files),
        CHAT => Some(Mode::Chats),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use layout::{CONSOLE, TERMINAL};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::BROWSER;

    #[test]
    fn each_pane_type_names_the_surface_it_belongs_to() {
        const CASES: [(&str, Option<Mode>); 6] = [
            (EDITOR, Some(Mode::Files)),
            (CHAT, Some(Mode::Chats)),
            (TERMINAL, None),
            (BROWSER, None),
            (CONSOLE, None),
            ("ext.board", None),
        ];
        for (type_id, mode) in CASES {
            assert_eq!(surface_of(type_id), mode, "{type_id}");
        }
    }
}
