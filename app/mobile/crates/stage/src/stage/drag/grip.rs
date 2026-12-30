use crate::stage::drag::hold::Hold;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Grip {
    pub(crate) hold: Hold,
    pub(crate) travelled: f32,
}
