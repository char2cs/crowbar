use sidebar::ProjectId;

#[derive(Debug, Clone, PartialEq)]
pub struct SpaceBlend {
    pub from: ProjectId,
    pub to: ProjectId,
    pub progress: f32,
}
