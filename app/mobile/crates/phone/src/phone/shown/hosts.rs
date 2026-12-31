use gradient::SpaceTheme;

pub trait Hosts {
    fn theme(
        &self,
        space: Option<&str>,
    ) -> SpaceTheme;

    fn read(
        &self,
        thread: Option<&str>,
    );

    fn come_back(&self);
}
