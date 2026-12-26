use chord::{Keystroke, Modifier, Modifiers, PhysicalKey};
use gpui::App;

pub(super) const PRIMARY_IS_COMMAND: bool = cfg!(target_os = "macos");

pub(super) fn heard(
    stroke: &gpui::Keystroke,
    cx: &App,
) -> Keystroke {
    keystroke_of(stroke, physical_of(stroke, cx))
}

#[cfg(target_os = "linux")]
fn physical_of(
    stroke: &gpui::Keystroke,
    cx: &App,
) -> Option<PhysicalKey> {
    crate::system::adapters::storage::key_places::of(stroke, modifiers_of(stroke.modifiers), cx)
}

#[cfg(not(target_os = "linux"))]
fn physical_of(
    _stroke: &gpui::Keystroke,
    _cx: &App,
) -> Option<PhysicalKey> {
    None
}

pub(super) fn keystroke_of(
    stroke: &gpui::Keystroke,
    physical: Option<PhysicalKey>,
) -> Keystroke {
    Keystroke {
        modifiers: modifiers_of(stroke.modifiers),
        key: stroke.key.clone(),
        physical,
    }
}

pub(super) fn holds_unnamed_modifier(modifiers: gpui::Modifiers) -> bool {
    if PRIMARY_IS_COMMAND {
        return modifiers.control;
    }
    modifiers.platform
}

pub(super) fn modifiers_of(modifiers: gpui::Modifiers) -> Modifiers {
    let primary =
        (PRIMARY_IS_COMMAND && modifiers.platform) || (!PRIMARY_IS_COMMAND && modifiers.control);
    let held = [
        (primary, Modifier::Primary),
        (modifiers.shift, Modifier::Shift),
        (modifiers.alt, Modifier::Alt),
    ];
    held.into_iter()
        .filter(|(down, _)| *down)
        .map(|(_, modifier)| modifier)
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn native_os() -> gpui::OperatingSystem {
        if cfg!(target_os = "macos") {
            return gpui::OperatingSystem::Mac;
        }
        gpui::OperatingSystem::Linux
    }

    #[test]
    fn a_digit_key_typing_a_symbol_under_shift_still_selects_its_project() {
        let typed = gpui::Keystroke::parse_with_os("secondary-@", native_os()).unwrap();
        let held = gpui::Keystroke::parse_with_os("secondary-shift-2", native_os()).unwrap();
        let physical = PhysicalKey {
            code: held.key,
            modifiers: modifiers_of(held.modifiers),
        };
        assert_eq!(
            keymap::project_slot_of_stroke(&keystroke_of(&typed, Some(physical))),
            Some(2)
        );
    }

    #[test]
    fn a_typed_key_becomes_a_chord() {
        let stroke = gpui::Keystroke::parse_with_os("secondary-shift-t", native_os()).unwrap();
        assert_eq!(
            keystroke_of(&stroke, None).chord().as_deref(),
            Some("mod+shift+t")
        );
    }
}
