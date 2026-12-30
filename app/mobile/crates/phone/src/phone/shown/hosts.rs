use gradient::SpaceTheme;

pub trait Hosts {
    fn theme(
        &self,
        space: Option<&str>,
    ) -> SpaceTheme;

    fn come_back(&self);
}
