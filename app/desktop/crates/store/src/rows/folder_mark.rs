use sidebar::{AvatarTint, Mark};

use crate::live::FolderRecord;
use crate::live::IconCache;
use crate::rows::owned_row::label_of;

const IMAGE_PREFIX: &str = "image:";
const FALLBACK_LETTER: char = 'R';

pub(crate) fn of(
    folder: &FolderRecord,
    nested: bool,
    icons: &IconCache,
) -> Option<Mark> {
    let icon = folder.style.icon.as_str();
    if icon.is_empty() {
        return (!nested).then(|| letter_of(folder));
    }
    if icon.starts_with(IMAGE_PREFIX) {
        return Some(image_of(folder, icons));
    }
    (!is_icon_name(icon)).then(|| Mark::Emoji(icon.to_owned()))
}

fn letter_of(folder: &FolderRecord) -> Mark {
    let letter = [label_of(folder), folder.name.clone()]
        .iter()
        .find_map(|text| text.chars().next())
        .map_or(FALLBACK_LETTER, |first| first.to_ascii_uppercase());
    Mark::Letter {
        letter,
        tint: AvatarTint::default(),
    }
}

fn image_of(
    folder: &FolderRecord,
    icons: &IconCache,
) -> Mark {
    icons
        .file_for(&folder.id, &folder.style.icon)
        .map_or(Mark::Fallback, |path| Mark::Image(path.into()))
}

fn is_icon_name(text: &str) -> bool {
    text.chars()
        .all(|char| char.is_ascii_alphanumeric() || matches!(char, '-' | '_'))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn folder(
        icon: &str,
        label: &str,
    ) -> FolderRecord {
        let mut folder = FolderRecord::default();
        folder.id = "f".into();
        folder.style.icon = icon.into();
        folder.style.label = label.into();
        folder
    }

    fn letter(letter: char) -> Option<Mark> {
        Some(Mark::Letter {
            letter,
            tint: AvatarTint::default(),
        })
    }

    #[test]
    fn an_icon_maps_to_a_letter_tile_an_emoji_or_nothing() {
        let icons = IconCache::default();
        let cases = [
            (
                "no icon on a top-level folder",
                ("", "crowbar", false),
                letter('C'),
            ),
            ("no icon on a nested folder", ("", "crowbar", true), None),
            (
                "a nameless folder",
                ("", "", false),
                letter(FALLBACK_LETTER),
            ),
            (
                "an emoji",
                ("🦀", "x", true),
                Some(Mark::Emoji("🦀".into())),
            ),
            ("a built-in icon name", ("git-branch", "x", false), None),
            (
                "an image not downloaded yet",
                ("image:ab12", "x", false),
                Some(Mark::Fallback),
            ),
        ];
        for (name, (icon, label, nested), expected) in cases {
            assert_eq!(of(&folder(icon, label), nested, &icons), expected, "{name}");
        }
    }
}
