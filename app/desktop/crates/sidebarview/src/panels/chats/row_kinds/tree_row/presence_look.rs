use gpui::{Div, Stateful, Styled};
use sidebar::Presence;
use ui::{Palette, Surface};

use crate::panels::chats::row_elements::{row_wash, selected_look};

pub(super) fn presented(
    shell: Stateful<Div>,
    (presence, share): (Presence, f32),
    palette: &Palette,
) -> Stateful<Div> {
    match presence {
        Presence::Current => selected_look(shell, palette),
        Presence::Absent => shell.bg(row_wash(palette).opacity(share)),
    }
}

pub(super) fn ink_surface(presence: Presence) -> Surface {
    match presence {
        Presence::Current => Surface::Window,
        Presence::Absent => Surface::Chrome,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_current_row_inks_as_the_window_and_the_others_as_the_chrome() {
        let cases = [
            (Presence::Current, Surface::Window),
            (Presence::Absent, Surface::Chrome),
        ];
        for (presence, surface) in cases {
            assert_eq!(ink_surface(presence), surface);
        }
    }
}
