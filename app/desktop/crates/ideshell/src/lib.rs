mod ide_menu_action;
mod ideshell;
mod page;
mod tabbar;
#[cfg(test)]
mod test_support;

pub use ide_menu_action::{IDE_MENU, IdeMenuAction};
pub use ideshell::{NEW_CHAT, chat_of, file_chat_of, file_path, is_file, tab_look};
pub use page::page_theme::{color_scheme, ground_tokens_of, page_color, surface_color, tokens_of};
pub use page::page_toast::page_toast;
pub use page::tone_color::tone_color;
pub use tabbar::action::path_action::PathAction;
pub use tabbar::action::tab_action::TabAction;
pub use tabbar::action::tab_actions::{StripKeys, TabActions, TabMenu, TabMove, TabOverflow};
pub use tabbar::closed_for_room::closed_for_room;
pub use tabbar::look::file_glyph::FileGlyph;
pub use tabbar::look::panel_icons::panel_icons;
pub use tabbar::look::tab_access::TabAccess;
pub use tabbar::look::tab_keep::TabKeep;
pub use tabbar::look::tab_look::TabLook;
pub use tabbar::look::tab_looks::TabLooks;
pub use tabbar::strip::overflow_entry::OverflowEntry;
pub use tabbar::strip::pane_strip::{PaneStrip, STRIP_HEIGHT};
pub use tabbar::tab::end::tab_end::TabEnd;
pub use tabbar::tab::strip_tab::StripTab;
pub use tabbar::tab::tab_state::TabState;
