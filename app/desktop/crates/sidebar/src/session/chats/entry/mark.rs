use crate::session::chats::entry::avatar_tint::AvatarTint;

use std::path::PathBuf;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Mark {
    Letter { letter: char, tint: AvatarTint },
    Emoji(String),
    Icon(String),
    Image(PathBuf),
    Fallback,
}
