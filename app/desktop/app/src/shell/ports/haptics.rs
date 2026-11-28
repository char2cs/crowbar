use std::fmt::Debug;

pub(crate) trait Haptics: Debug {
    fn tick(&self);
}
