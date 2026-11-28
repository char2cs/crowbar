/// What the editor keeps from one opening to the next, as Zen keeps it per window.
#[derive(Debug, Clone, Copy, Default, PartialEq)]
pub struct PickerMemory {
    pub(crate) ticked: Option<f64>,
    pub(crate) page: usize,
    pub(crate) swallows_click: bool,
}
