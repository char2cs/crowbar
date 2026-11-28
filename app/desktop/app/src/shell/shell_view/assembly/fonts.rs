use crate::shell::shell_view::settings::family_names::FamilyNames;

#[derive(Default)]
pub(crate) struct Fonts {
    pub(crate) families: FamilyNames,
    pub(crate) installed: store::SystemFonts,
}
