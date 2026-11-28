use std::fmt::Debug;

use gradient::Rgb;

pub(crate) trait ColorChooser: Debug {
    fn choose(
        &self,
        initial: Rgb,
        picked: async_channel::Sender<Rgb>,
    );

    fn dismiss(&self);
}
