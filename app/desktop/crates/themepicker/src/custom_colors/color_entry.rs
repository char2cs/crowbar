/// How the editor takes a custom colour on this platform.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ColorEntry {
    /// A swatch that asks the host for the system colour chooser.
    Chooser,
    /// A field for a hex value.
    HexField,
}
