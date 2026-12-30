use sidebar::Project;

pub(crate) struct Chip<'a> {
    pub(crate) space: &'a Project,
    pub(crate) width: f32,
    pub(crate) near: f32,
}
