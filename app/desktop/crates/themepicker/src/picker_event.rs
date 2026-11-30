use gradient::SpaceTheme;
use ui::ThemeMode;

#[derive(Debug, Clone, PartialEq)]
#[non_exhaustive]
pub enum PickerEvent {
    Previewed(SpaceTheme),
    Changed(SpaceTheme),
    Scheme(ThemeMode),
    Tick,
}
