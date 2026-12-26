#[derive(Debug, Clone, Copy, PartialEq)]
pub enum OverviewStep {
    Pass,
    Swallow,
    Pull { progress: f32, dip: f32 },
    Shut { progress: f32 },
    Show { velocity: f32 },
    Hide { velocity: f32 },
}
