use sidebar::Mode;

use crate::panes::kinds::core_panes::{CHAT, EDITOR, REVIEW};

pub(crate) fn surface_of(type_id: &str) -> Option<Mode> {
    match type_id {
        EDITOR => Some(Mode::Files),
        REVIEW => Some(Mode::Changes),
        CHAT => Some(Mode::Chats),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::kinds::core_panes::{BROWSER, CONSOLE, TERMINAL};

    #[test]
    fn each_pane_type_names_the_surface_it_belongs_to() {
        const CASES: [(&str, Option<Mode>); 7] = [
            (EDITOR, Some(Mode::Files)),
            (REVIEW, Some(Mode::Changes)),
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
