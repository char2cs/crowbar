use gradient::SpaceTheme;
use keymap::Keymap;
use settings::LookChoice;

pub trait Hosts {
    fn theme(
        &self,
        space: Option<&str>,
    ) -> SpaceTheme;

    fn read(
        &self,
        thread: Option<&str>,
    );

    fn look(&self) -> LookChoice;

    fn keymap(&self) -> Keymap;

    fn come_back(&self);
}
