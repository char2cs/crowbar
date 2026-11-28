use gradient::{Rgb, SpaceTheme};
use ui::ThemeMode;

/// What the editor asks of its host.
#[derive(Debug, Clone, PartialEq)]
#[non_exhaustive]
pub enum PickerEvent {
    /// A gesture still held shows this theme: paint it, keep nothing.
    Previewed(SpaceTheme),
    /// The space's theme is now this one: save it and paint it.
    Changed(SpaceTheme),
    /// A scheme button asks for this app-wide mode.
    Scheme(ThemeMode),
    /// Escape was pressed in one of its text fields: close the editor.
    Dismissed,
    /// A notch was crossed: give one haptic tick.
    Tick,
    /// The custom colour swatch, showing this colour, asks for the system's chooser. Answer with
    /// [`ThemePicker::set_chosen`](crate::ThemePicker::set_chosen).
    ChooseColor(Rgb),
}
